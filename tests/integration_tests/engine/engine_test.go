//go:build integration
// +build integration

package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/paths"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/deploy"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

var cwd, _ = os.Getwd()

var wf schema.Workflow = schema.Workflow{
	Id: "engine-test",
	Config: schema.WorkflowConfig{
		Region: map[schema.CloudProvider]string{
			schema.CloudProviderAWS: "eu-west-2",
			schema.CloudProviderGCP: "europe-west2",
		},
		Bucket: schema.CloudProviderAWS,
		Container: schema.WorkflowContainerConfig{
			CPU:    "1",
			Memory: 512,
			Cloud:  schema.CloudProviderGCP,
		},
	},
	Tasks: []schema.Task{
		{
			Id:   "task1",
			Type: schema.TaskTypeFunction,
			Config: &schema.FunctionConfig{
				BaseConfig: schema.BaseConfig{
					Cloud:      schema.CloudProviderAWS,
					Memory:     128,
					Start:      new(true),
					Successors: &[]string{"task2"},
				},
				Runtime: "python3.14",
				Handler: cwd + "/program/handler.handler",
				Timeout: 10,
			},
			Outputs: []schema.TaskOutput{
				{
					Id:   "item",
					Type: schema.OutputTypeArray,
				},
			},
		},
		{
			Id:   "task2",
			Type: schema.TaskTypeFunction,
			Config: &schema.FunctionConfig{
				BaseConfig: schema.BaseConfig{
					Cloud:      schema.CloudProviderAWS,
					Memory:     128,
					Successors: &[]string{"task3"},
					Scatter: &schema.TaskScatter{
						TaskId:   "task1",
						OutputId: "item",
					},
				},
				Runtime: "python3.14",
				Handler: cwd + "/program/handler.handler",
				Timeout: 10,
			},
			Outputs: []schema.TaskOutput{
				{
					Id:   "item",
					Type: schema.OutputTypeNumber,
				},
			},
		},
		{
			Id:   "task3",
			Type: schema.TaskTypeFunction,
			Config: &schema.FunctionConfig{
				BaseConfig: schema.BaseConfig{
					Cloud:      schema.CloudProviderAWS,
					Memory:     128,
					Successors: &[]string{"task4"},
					Follow:     new("task2"),
				},
				Runtime: "go",
				Handler: cwd + "/program",
				Timeout: 10,
			},
			Outputs: []schema.TaskOutput{
				{
					Id:   "item",
					Type: schema.OutputTypeNumber,
				},
			},
			Inputs: []schema.TaskInput{{
				TaskId:   "task2",
				OutputId: "item",
			}},
		},
		{
			Id:   "task4",
			Type: schema.TaskTypeContainer,
			Config: &schema.ContainerConfig{
				BaseConfig: schema.BaseConfig{
					Cloud:  schema.CloudProviderGCP,
					Memory: 512,
				},
				CPU:     "1",
				Context: cwd + "/program",
			},
			Inputs: []schema.TaskInput{{
				TaskId:   "task3",
				OutputId: "item",
			}},
		},
	},
}

func TestRunEngine(t *testing.T) {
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

	wd, err := deploy.NewWorkflowDeployer(
		t.Context(),
		wf,
		stack,
		registry.NewRegistry,
		bundler.Bundle,
		paths,
		"run",
	)
	assert.NoError(t, err)

	_, _, err = wd.Deploy(t.Context())
	assert.NoError(t, err)

	outputs, err := stack.GetOutputs(t.Context())
	assert.NoError(t, err)
	assert.Contains(t, outputs, "engine-test-run-engine-job")
	jobLocation := outputs["engine-test-run-engine-job"].Value.(string)

	tk := &task.Task{
		Id:    "engine",
		Cloud: schema.CloudProviderGCP,
		Type:  schema.TaskTypeContainer,
		Outputs: map[string]any{
			"engine-test-run-engine-job": jobLocation,
		},
	}

	runner, err := runner.NewRunner(tk, "engine-test", "run", "europe-west2")
	assert.NoError(t, err)

	_, err = runner.Run(t.Context(), nil)
	assert.NoError(t, err)

	err = wd.Destroy(t.Context())
	assert.NoError(t, err)

	err = stack.RemoveStack(t.Context())
	assert.NoError(t, err)

	os.RemoveAll(cwd + "/.workflow")
}
