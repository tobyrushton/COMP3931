//go:build integration
// +build integration

package deploy_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

const (
	stackName   = "deploy"
	projectName = "integration-test"
)

func TestDeploy(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	err = os.Mkdir(cwd+"/.workflow", 0755)
	assert.NoError(t, err)
	err = os.Mkdir(cwd+"/.workflow/pulumi", 0755)
	assert.NoError(t, err)

	stack := stack.NewStack()

	defer func() {
		err := stack.RemoveStack(t.Context())
		require.NoError(t, err)
		os.RemoveAll(cwd + "/.workflow")
	}()

	wd, err := workflow.NewWorkflowDeployer(
		t.Context(),
		schema.Schema{
			Id: projectName,
			Config: schema.Config{
				Region: "eu-west-2",
			},
			Tasks: []schema.Task{
				{
					Id: "task1",
					Config: schema.TaskConfig{
						Type:       "function",
						Cloud:      "aws",
						Runtime:    "go",
						Successors: []string{"task2"},
						Start:      true,
						Path:       cwd + "/program",
					},
				}, {
					Id: "task2",
					Config: schema.TaskConfig{
						Type:       "function",
						Cloud:      "aws",
						Runtime:    "python3.14",
						Successors: []string{"task3"},
						Start:      false,
						Path:       cwd + "/program/handler.lambda_handler",
					},
				},
				{
					Id: "task3",
					Config: schema.TaskConfig{
						Cloud:      "aws",
						Type:       "container",
						Successors: []string{},
						Start:      false,
						Path:       cwd + "/program",
					},
				},
			},
		},
		stack,
		registry.NewRegistry,
		bundler.Bundle,
		cwd+"/.workflow",
		stackName,
	)
	assert.NoError(t, err)

	outputs, err := wd.Deploy(t.Context())
	assert.NoError(t, err)

	for _, task := range outputs {
		if task.Type == "function" {
			if task.Cloud == "aws" {
				testLambdaExecution(t, &task)
			}
		} else { // testing contaienrs
			if task.Cloud == "aws" {
				testFargateExecution(t, &task)
			}
		}
	}

	err = wd.Destroy(t.Context())
	assert.NoError(t, err)
}

func testLambdaExecution(t *testing.T, task *workflow.TaskOutput) {
	a, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s", projectName, stackName, task.Id))
	require.True(t, ok)

	arn, ok := a.(string)
	require.True(t, ok)

	cfg, err := config.LoadDefaultConfig(t.Context())
	assert.NoError(t, err)

	client := lambda.NewFromConfig(cfg)

	res, err := client.Invoke(
		t.Context(),
		&lambda.InvokeInput{
			FunctionName: &arn,
		},
	)

	assert.NoError(t, err)
	assert.Equal(t, 200, int(res.StatusCode))

	var resPayload string
	err = json.Unmarshal(res.Payload, &resPayload)
	assert.NoError(t, err)
	assert.Equal(t, "Hello, World!", resPayload)
}

func testFargateExecution(t *testing.T, task *workflow.TaskOutput) {
	ta, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-task-arn", projectName, stackName, task.Id))
	require.True(t, ok)

	taskArn, ok := ta.(string)
	require.True(t, ok)

	ca, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-cluster-arn", projectName, stackName, task.Id))
	require.True(t, ok)

	clusterArn, ok := ca.(string)
	require.True(t, ok)

	sa, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-subnets", projectName, stackName, task.Id))
	require.True(t, ok)

	rawSubnets, ok := sa.([]interface{})
	require.True(t, ok)

	subnets := make([]string, len(rawSubnets))
	for i, s := range rawSubnets {
		subnets[i], ok = s.(string)
		require.True(t, ok)
	}

	sgId, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-sg", projectName, stackName, task.Id))
	require.True(t, ok)

	sgIdStr, ok := sgId.(string)
	require.True(t, ok)

	cfg, err := config.LoadDefaultConfig(t.Context())
	assert.NoError(t, err)

	client := ecs.NewFromConfig(cfg)

	input := &ecs.RunTaskInput{
		Cluster:        aws.String(clusterArn),
		TaskDefinition: aws.String(taskArn),
		LaunchType:     types.LaunchTypeFargate,
		NetworkConfiguration: &types.NetworkConfiguration{
			AwsvpcConfiguration: &types.AwsVpcConfiguration{
				Subnets:        subnets,
				SecurityGroups: []string{sgIdStr},
				AssignPublicIp: types.AssignPublicIpEnabled,
			},
		},
	}

	// run the task
	output, err := client.RunTask(t.Context(), input)
	assert.NoError(t, err)

	require.Len(t, output.Tasks, 1)
	runningTaskArn := *output.Tasks[0].TaskArn

	// wait for the task to stop
	waiter := ecs.NewTasksStoppedWaiter(client)
	err = waiter.Wait(t.Context(), &ecs.DescribeTasksInput{
		Cluster: aws.String(clusterArn),
		Tasks:   []string{runningTaskArn},
	}, 60*time.Second)
	assert.NoError(t, err)

	// check the exit code of the task
	describe, err := client.DescribeTasks(t.Context(), &ecs.DescribeTasksInput{
		Cluster: aws.String(clusterArn),
		Tasks:   []string{runningTaskArn},
	})

	assert.NoError(t, err)
	assert.Len(t, describe.Tasks, 1)
	taskDesc := describe.Tasks[0]
	assert.Len(t, taskDesc.Containers, 1)
	container := taskDesc.Containers[0]
	assert.Equal(t, int32(0), aws.ToInt32(container.ExitCode))
}
