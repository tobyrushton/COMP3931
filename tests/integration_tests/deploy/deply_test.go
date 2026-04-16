//go:build integration
// +build integration

package deploy_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	publishing "cloud.google.com/go/eventarc/publishing/apiv1"
	"cloud.google.com/go/eventarc/publishing/apiv1/publishingpb"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/paths"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
	"github.com/tobyrushton/COMP3931/pkg/workflow/task"
	"google.golang.org/api/run/v2"
)

const (
	stackName   = "deploy"
	projectName = "integration-test"
	gcpRegion   = "europe-west1"
)

var (
	boolTrue = true
)

func TestDeployWorkflow(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	assert.NoError(t, err)

	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()
	os.Args = []string{filepath.Join(cwd, "test.exe")}

	paths, err := paths.New()
	assert.NoError(t, err)

	stack := stack.NewStack()

	defer func() {
		err := stack.RemoveStack(t.Context())
		assert.NoError(t, err)
	}()

	wd, err := workflow.NewWorkflowDeployer(
		t.Context(),
		schema.Workflow{
			Id: projectName,
			Config: schema.WorkflowConfig{
				Region: map[schema.CloudProvider]string{
					schema.CloudProviderAWS: "eu-west-2",
					schema.CloudProviderGCP: gcpRegion,
				},
			},
			Tasks: []schema.Task{
				{
					Id:   "task1",
					Type: schema.TaskTypeFunction,
					Config: &schema.FunctionConfig{
						BaseConfig: schema.BaseConfig{
							Cloud:      "aws",
							Memory:     128,
							Successors: &[]string{"task2"},
							Start:      &boolTrue,
						},
						Runtime: "go",
						Handler: cwd + "/program",
						Timeout: 10,
					},
				}, {
					Id:   "task2",
					Type: schema.TaskTypeFunction,
					Config: &schema.FunctionConfig{
						BaseConfig: schema.BaseConfig{
							Successors: &[]string{"task3"},
							Cloud:      "aws",
							Memory:     128,
						},
						Runtime: "python3.14",
						Handler: cwd + "/program/handler.lambda_handler",
						Timeout: 10,
					},
				},
				{
					Id:   "task3",
					Type: schema.TaskTypeContainer,
					Config: &schema.ContainerConfig{
						BaseConfig: schema.BaseConfig{
							Cloud:  "aws",
							Memory: 512,
						},
						Context: cwd + "/program",
						CPU:     "256",
					},
				}, {
					Id:   "task4",
					Type: schema.TaskTypeFunction,
					Config: &schema.FunctionConfig{
						BaseConfig: schema.BaseConfig{
							Cloud:  "gcp",
							Memory: 128,
						},
						Runtime: "go126",
						Handler: cwd + "/program/gcp/HelloWorld",
						Timeout: 10,
					},
				}, {
					Id:   "task5",
					Type: schema.TaskTypeFunction,
					Config: &schema.FunctionConfig{
						BaseConfig: schema.BaseConfig{
							Cloud:  "gcp",
							Memory: 128,
						},
						Runtime: "python314",
						Handler: cwd + "/program/gcp/hello",
						Timeout: 10,
					},
				},
				{
					Id:   "task6",
					Type: schema.TaskTypeContainer,
					Config: &schema.ContainerConfig{
						BaseConfig: schema.BaseConfig{
							Cloud:  "gcp",
							Memory: 512,
						},
						Context: cwd + "/program",
						CPU:     "1",
					},
				},
			},
		},
		stack,
		registry.NewRegistry,
		bundler.Bundle,
		paths,
		stackName,
	)
	assert.NoError(t, err)

	outputs, err := wd.Deploy(t.Context())
	assert.NoError(t, err)

	for _, task := range outputs {
		if task.Type == "function" {
			if task.Cloud == "aws" {
				testLambdaExecution(t, &task)
			} else if task.Cloud == "gcp" {
				testGCPFunctionExecution(t, &task)
			}
		} else { // testing contaienrs
			if task.Cloud == "aws" {
				testFargateExecution(t, &task)
			} else if task.Cloud == "gcp" {
				testGCPJobExecution(t, &task)
			}
		}
	}

	err = wd.Destroy(t.Context())
	assert.NoError(t, err)
}

func TestDeployBuckets(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	assert.NoError(t, err)

	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()
	os.Args = []string{filepath.Join(cwd, "test.exe")}

	paths, err := paths.New()
	assert.NoError(t, err)

	statePath, err := paths.Pulumi()
	assert.NoError(t, err)

	stack := stack.NewStack()

	err = stack.Init(
		t.Context(),
		"buckets",
		projectName,
		statePath,
		func(ctx *pulumi.Context) error {
			gcpRegistry, err := registry.NewRegistry(
				ctx,
				schema.CloudProviderGCP,
				projectName,
				"buckets",
				"europe-west1",
			)
			if err != nil {
				return err
			}

			err = gcpRegistry.DeployBucket(ctx, "test")

			awsRegistry, err := registry.NewRegistry(
				ctx,
				schema.CloudProviderAWS,
				projectName,
				"buckets",
				"eu-west-2",
			)
			if err != nil {
				return err
			}

			return awsRegistry.DeployBucket(ctx, "test")
		},
	)
	assert.NoError(t, err)

	err = stack.Cancel(t.Context())

	_, err = stack.Up(t.Context(), optup.ProgressStreams(os.Stdout))
	assert.NoError(t, err)

	_, err = stack.Destroy(t.Context(), optdestroy.ProgressStreams(os.Stdout))
	assert.NoError(t, err)

	err = stack.RemoveStack(t.Context())
	assert.NoError(t, err)
}

func TestMain(t *testing.M) {
	c := t.Run()

	// clean up the workflow file
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Failed to get current working directory: %v\n", err)
		os.Exit(1)
	}

	os.RemoveAll(cwd + "/.workflow")
	os.Exit(c)
}

func testLambdaExecution(t *testing.T, task *task.TaskOutput) {
	t.Helper()

	a, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s", projectName, stackName, task.Id))
	assert.True(t, ok)

	arn, ok := a.(string)
	assert.True(t, ok)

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

func testFargateExecution(t *testing.T, task *task.TaskOutput) {
	t.Helper()

	ta, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-task-arn", projectName, stackName, task.Id))
	assert.True(t, ok)

	taskArn, ok := ta.(string)
	assert.True(t, ok)

	ca, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-cluster-arn", projectName, stackName, task.Id))
	assert.True(t, ok)

	clusterArn, ok := ca.(string)
	assert.True(t, ok)

	sa, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-subnets", projectName, stackName, task.Id))
	assert.True(t, ok)

	rawSubnets, ok := sa.([]interface{})
	assert.True(t, ok)

	subnets := make([]string, len(rawSubnets))
	for i, s := range rawSubnets {
		subnets[i], ok = s.(string)
		assert.True(t, ok)
	}

	sgId, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-sg", projectName, stackName, task.Id))
	assert.True(t, ok)

	sgIdStr, ok := sgId.(string)
	assert.True(t, ok)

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

	assert.Len(t, output.Tasks, 1)
	runningTaskArn := *output.Tasks[0].TaskArn

	// wait for the task to stop
	waiter := ecs.NewTasksStoppedWaiter(client)
	err = waiter.Wait(t.Context(), &ecs.DescribeTasksInput{
		Cluster: aws.String(clusterArn),
		Tasks:   []string{runningTaskArn},
	}, 120*time.Second)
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

func testGCPFunctionExecution(t *testing.T, task *task.TaskOutput) {
	t.Helper()

	a, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-url", projectName, stackName, task.Id))
	assert.True(t, ok)

	url, ok := a.(string)
	assert.True(t, ok)

	res, err := http.Get(url)
	assert.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)

	buf := make([]byte, 1024)
	n, err := res.Body.Read(buf)
	assert.NoError(t, err)

	// some handlers will return a \n while others wont, so just check prefix.
	assert.True(t, strings.HasPrefix(string(buf[:n]), "Hello, World!"))
}

func testGCPJobExecution(t *testing.T, task *task.TaskOutput) {
	t.Helper()

	bID, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-bus-id", projectName, stackName, task.Id))
	assert.True(t, ok)

	busId, ok := bID.(string)
	assert.True(t, ok)

	jName, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-job", projectName, stackName, task.Id))
	assert.True(t, ok)

	jobName, ok := jName.(string)
	assert.True(t, ok)

	// leave time for pipeline to start
	time.Sleep(1 * time.Minute)

	pubClient, err := publishing.NewPublisherClient(t.Context())
	assert.NoError(t, err)
	defer pubClient.Close()

	ce := map[string]any{
		"id":          fmt.Sprintf("it-%d", time.Now().UnixNano()),
		"source":      "integration-test",
		"specversion": "1.0",
		"type":        "google.cloud.pubsub.topic.v1.messagePublished",
		"data": map[string]any{
			"task": task.Id,
		},
	}

	ceJSON, err := json.Marshal(ce)
	assert.NoError(t, err)

	publishRes, err := pubClient.Publish(t.Context(), &publishingpb.PublishRequest{
		MessageBus: busId,
		Format: &publishingpb.PublishRequest_JsonMessage{
			JsonMessage: string(ceJSON),
		},
	})
	assert.NoError(t, err)
	t.Logf("Publish response: %v", publishRes)

	runSvc, err := run.NewService(t.Context())
	assert.NoError(t, err)

	assert.Eventually(t, func() bool {
		job, err := runSvc.Projects.Locations.Jobs.Get(jobName).Do()
		if err != nil {
			return false
		}

		if job.LatestCreatedExecution == nil {
			return false
		}

		terminalStatus := job.LatestCreatedExecution.CompletionStatus

		return terminalStatus == "EXECUTION_SUCCEEDED"
	}, 4*time.Minute, 5*time.Second, "job did not execute after publish")
}
