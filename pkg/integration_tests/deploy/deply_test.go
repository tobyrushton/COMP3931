//go:build integration
// +build integration

package deploy_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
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
			Id: "test-deploy",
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
		"test",
	)
	assert.NoError(t, err)

	outputs, err := wd.Deploy(t.Context())
	assert.NoError(t, err)

	err = stack.Cancel(t.Context())
	assert.NoError(t, err)

	cfg, err := config.LoadDefaultConfig(t.Context())
	assert.NoError(t, err)

	client := lambda.NewFromConfig(cfg)

	for id, task := range outputs {
		if id == "task3" {
			continue
		}
		arn := task.Value.(string)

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
		assert.Equal(t, "Hello, World!", resPayload, fmt.Sprintf("for function %s", arn))
	}

	err = wd.Destroy(t.Context())
	assert.NoError(t, err)
}
