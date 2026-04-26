package runner

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
	"google.golang.org/api/option"
	"google.golang.org/api/run/v2"
)

type GCPJobRunner struct {
	jobName string
}

func NewGCPJobRunner(task *task.Task, projectName, stackName string) (*GCPJobRunner, error) {
	jName, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-job", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	jobName, ok := jName.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}

	return &GCPJobRunner{
		jobName: jobName,
	}, nil
}

func (r *GCPJobRunner) Run(ctx context.Context, inputs map[string]any) (map[string]any, error) {
	clientOpts := make([]option.ClientOption, 0)
	if key := os.Getenv("GOOGLE_CREDENTIALS"); key != "" {
		json, err := base64.StdEncoding.DecodeString(key)
		if err != nil {
			return nil, fmt.Errorf("failed to decode GOOGLE_CREDENTIALS: %w", err)
		}
		clientOpts = append(clientOpts, option.WithAuthCredentialsJSON(option.ServiceAccount, json))
	}
	runSvc, err := run.NewService(ctx, clientOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create Cloud Run service: %w", err)
	}

	bucketKey := uuid.New().String() + ".json"

	var opts run.GoogleCloudRunV2RunJobRequest
	if inputs != nil {
		inputs["bucketKey"] = bucketKey
		inputsJson, err := json.Marshal(inputs)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal inputs: %w", err)
		}

		opts = run.GoogleCloudRunV2RunJobRequest{
			Overrides: &run.GoogleCloudRunV2Overrides{
				ContainerOverrides: []*run.GoogleCloudRunV2ContainerOverride{
					{
						Env: []*run.GoogleCloudRunV2EnvVar{
							{Name: "INPUTS", Value: string(inputsJson)},
						},
					},
				},
			},
		}
	}

	res, err := runSvc.Projects.Locations.Jobs.Run(r.jobName, &opts).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to run GCP job: %w", err)
	}

	var meta struct {
		Name string `json:"name"`
	}

	err = json.Unmarshal(res.Metadata, &meta)
	if err != nil {
		return nil, fmt.Errorf("failed to parse job run response: %w", err)
	}

	execName := meta.Name
	err = waitForJobCompletion(ctx, runSvc, execName)
	if err != nil {
		return nil, fmt.Errorf("job execution failed: %w", err)
	}

	if inputs == nil {
		return nil, nil
	}
	bucketName := inputs["bucketName"].(string)
	bucketRegion := inputs["bucketRegion"].(string)
	bucketType := inputs["bucketType"].(schema.CloudProvider)
	if bucketName == "" || bucketType == "" || bucketRegion == "" {
		return nil, nil
	}

	bucket, err := bucket.NewBucket(ctx, bucketType, bucketName, bucketRegion)
	if err != nil {
		return nil, fmt.Errorf("failed to open bucket: %w", err)
	}
	defer bucket.Close()

	// we can ignore error here because if the output is not found, it will just return nil which is what we want
	out, _ := bucket.GetOutput(ctx, bucketKey)
	return out, nil
}

func (r *GCPJobRunner) Start(ctx context.Context) error {
	clientOpts := make([]option.ClientOption, 0)
	if key := os.Getenv("GOOGLE_CREDENTIALS"); key != "" {
		json, err := base64.StdEncoding.DecodeString(key)
		if err != nil {
			return fmt.Errorf("failed to decode GOOGLE_CREDENTIALS: %w", err)
		}
		clientOpts = append(clientOpts, option.WithAuthCredentialsJSON(option.ServiceAccount, json))
	}
	runSvc, err := run.NewService(ctx, clientOpts...)
	if err != nil {
		return fmt.Errorf("failed to create Cloud Run service: %w", err)
	}

	_, err = runSvc.Projects.Locations.Jobs.Run(r.jobName, &run.GoogleCloudRunV2RunJobRequest{}).Do()
	if err != nil {
		return fmt.Errorf("failed to run GCP job: %w", err)
	}

	return nil
}

// we need to poll for the job completion, so this helper polls it every minute until it completes.
func waitForJobCompletion(ctx context.Context, runSvc *run.Service, execName string) error {
	ctx, cancel := context.WithTimeout(ctx, 24*time.Hour)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled or timed out")
		default:
			jobRun, err := runSvc.Projects.Locations.Jobs.Executions.Get(execName).Do()
			if err != nil {
				return fmt.Errorf("failed to get job execution status: %w", err)
			}

			for _, condition := range jobRun.Conditions {
				if condition.Type == "Completed" {
					switch condition.State {
					case "CONDITION_SUCCEEDED":
						return nil
					case "CONDITION_FAILED":
						return fmt.Errorf("execution failed")
					}
				}
			}

			time.Sleep(15 * time.Second)
		}
	}
}
