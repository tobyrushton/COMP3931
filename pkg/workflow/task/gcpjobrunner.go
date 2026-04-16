package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"google.golang.org/api/run/v2"
)

type GCPJobRunner struct {
	busId   string
	jobName string
}

func NewGCPJobRunner(task *TaskOutput, projectName, stackName string) (*GCPJobRunner, error) {
	bID, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-bus-id", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	busId, ok := bID.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}

	jName, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-job", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	jobName, ok := jName.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}

	return &GCPJobRunner{
		busId:   busId,
		jobName: jobName,
	}, nil
}

func (r *GCPJobRunner) Run(ctx context.Context) (map[string]any, error) {
	runSvc, err := run.NewService(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create Cloud Run service: %w", err)
	}

	res, err := runSvc.Projects.Locations.Jobs.Run(r.jobName, &run.GoogleCloudRunV2RunJobRequest{}).Do()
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

	// TODO: manage outputs for containers
	return nil, nil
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

			time.Sleep(1 * time.Minute)
		}
	}
}
