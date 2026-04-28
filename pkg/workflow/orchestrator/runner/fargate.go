package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/google/uuid"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

type FargateRunner struct {
	taskArn    string
	clusterArn string
	subnets    []string
	sgId       string
	region     string
}

func NewFargateRunner(task *task.Task, projectName, stackName, region string) (*FargateRunner, error) {
	ta, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-task-arn", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	taskArn, ok := ta.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}

	ca, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-cluster-arn", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	clusterArn, ok := ca.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}

	sa, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-subnets", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	rawSubnets, ok := sa.([]interface{})
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a slice of interfaces", task.Id)
	}

	subnets := make([]string, len(rawSubnets))
	for i, s := range rawSubnets {
		subnets[i], ok = s.(string)
		if !ok {
			return nil, fmt.Errorf("output for task %s contains non-string value", task.Id)
		}
	}

	sgId, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-sg", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	sgIdStr, ok := sgId.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}

	return &FargateRunner{
		taskArn:    taskArn,
		clusterArn: clusterArn,
		subnets:    subnets,
		sgId:       sgIdStr,
		region:     region,
	}, nil
}

func (r *FargateRunner) Run(ctx context.Context, inputs map[string]any) (map[string]any, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(r.region))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := ecs.NewFromConfig(cfg)

	input := &ecs.RunTaskInput{
		Cluster:        aws.String(r.clusterArn),
		TaskDefinition: aws.String(r.taskArn),
		LaunchType:     types.LaunchTypeFargate,
		NetworkConfiguration: &types.NetworkConfiguration{
			AwsvpcConfiguration: &types.AwsVpcConfiguration{
				Subnets:        r.subnets,
				SecurityGroups: []string{r.sgId},
				AssignPublicIp: types.AssignPublicIpEnabled,
			},
		},
	}

	bucketKey := uuid.New().String() + ".json"

	if inputs != nil {
		inputs["bucketKey"] = bucketKey
		inputsJson, err := json.Marshal(inputs)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal inputs: %w", err)
		}
		input.Overrides = &types.TaskOverride{
			ContainerOverrides: []types.ContainerOverride{
				{
					Name: aws.String("my-app"),
					Environment: []types.KeyValuePair{
						{
							Name:  aws.String("INPUTS"),
							Value: aws.String(string(inputsJson)),
						},
					},
				},
			},
		}
	}

	output, err := client.RunTask(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to run Fargate task: %w", err)
	}

	if len(output.Failures) > 0 {
		msg := "failed to run Fargate task:\n"
		for _, failure := range output.Failures {
			msg += fmt.Sprintf("Failure Reason: %s\n", aws.ToString(failure.Reason))
		}
		return nil, errors.New(msg)
	}

	if len(output.Tasks) == 0 {
		return nil, fmt.Errorf("no tasks started")
	}

	taskArn := aws.ToString(output.Tasks[0].TaskArn)

	// wait for task to complete. current timeout of 24 hours.
	waiter := ecs.NewTasksStoppedWaiter(client)
	err = waiter.Wait(ctx, &ecs.DescribeTasksInput{
		Cluster: aws.String(r.clusterArn),
		Tasks:   []string{taskArn},
	}, 24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("error waiting for task to stop: %w", err)
	}

	// check that the task completed successfully
	describe, err := client.DescribeTasks(ctx, &ecs.DescribeTasksInput{
		Cluster: aws.String(r.clusterArn),
		Tasks:   []string{taskArn},
	})
	if err != nil {
		return nil, fmt.Errorf("error describing task: %w", err)
	}

	if len(describe.Tasks) == 0 {
		return nil, fmt.Errorf("task not found")
	}

	var task *types.Task
	for _, t := range describe.Tasks {
		if aws.ToString(t.TaskArn) == taskArn {
			task = &t
			break
		}
	}

	if task == nil {
		return nil, fmt.Errorf("task not found in describe output")
	}

	container := task.Containers[0]
	if aws.ToInt32(container.ExitCode) != 0 {
		return nil, fmt.Errorf("task failed with exit code %d", aws.ToInt32(container.ExitCode))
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

func (r *FargateRunner) Start(ctx context.Context) error {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(r.region))
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := ecs.NewFromConfig(cfg)

	input := &ecs.RunTaskInput{
		Cluster:        aws.String(r.clusterArn),
		TaskDefinition: aws.String(r.taskArn),
		LaunchType:     types.LaunchTypeFargate,
		NetworkConfiguration: &types.NetworkConfiguration{
			AwsvpcConfiguration: &types.AwsVpcConfiguration{
				Subnets:        r.subnets,
				SecurityGroups: []string{r.sgId},
				AssignPublicIp: types.AssignPublicIpEnabled,
			},
		},
	}

	output, err := client.RunTask(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to run Fargate task: %w", err)
	}

	if len(output.Failures) > 0 {
		for _, failure := range output.Failures {
			fmt.Printf("Failure Reason: %s\n", aws.ToString(failure.Reason))
		}
	}

	if len(output.Tasks) == 0 {
		return fmt.Errorf("no tasks started")
	}

	return nil
}
