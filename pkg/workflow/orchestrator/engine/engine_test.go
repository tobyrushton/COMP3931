package engine

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/config"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/dag"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
	"github.com/tobyrushton/COMP3931/tests/fakes"
)

func TestEngine(t *testing.T) {
	r := &fakes.FakeRunner{}

	wf := schema.Workflow{
		Tasks: []schema.Task{
			{
				Id: "task1",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Start:      new(true),
						Successors: &[]string{"task2"},
					},
				},
				Outputs: []schema.TaskOutput{
					{Id: "output", Type: schema.OutputTypeArray},
				},
			},
			{
				Id: "task2",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Scatter: &schema.TaskScatter{
							TaskId:   "task1",
							OutputId: "output",
						},
						Successors: &[]string{"task3"},
					},
				},
				Outputs: []schema.TaskOutput{
					{Id: "output", Type: schema.OutputTypeArray},
				},
			},
			{
				Id: "task3",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Scatter: &schema.TaskScatter{
							TaskId:   "task2",
							OutputId: "output",
						},
						Successors: &[]string{"task4"},
					},
				},
			},
			{
				Id: "task4",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Follow:     new("task3"),
						Successors: &[]string{"task5"},
					},
				},
			},
			{
				Id: "task5",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Successors: &[]string{"task6"},
					},
				},
			},
			{
				Id: "task6",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{},
				},
			},
		},
	}

	dag := dag.New(wf)

	taskMap := make(map[string]task.Task)
	for _, t := range wf.Tasks {
		taskMap[t.Id] = task.Task{}
	}

	e := New(
		t.Context(),
		func(task *task.Task, projectName, stackName string) (runner.Runner, error) {
			return r, nil
		},
		dag,
		make(map[string]task.Task),
		config.Config{},
	)

	r.RunReturns(map[string]any{
		"output": []any{"1", "2", "3"},
	}, nil)

	err := e.Run()
	assert.NoError(t, err)
	assert.Equal(t, 24, r.RunCallCount())
	assert.Len(t, e.state, 24)

	assert.Contains(t, e.state, "task1")
	assert.Contains(t, e.state, "task2:0")
	assert.Contains(t, e.state, "task2:1")
	assert.Contains(t, e.state, "task2:2")
	assert.Contains(t, e.state, "task3:0:0")
	assert.Contains(t, e.state, "task3:0:1")
	assert.Contains(t, e.state, "task3:0:2")
	assert.Contains(t, e.state, "task3:1:0")
	assert.Contains(t, e.state, "task3:1:1")
	assert.Contains(t, e.state, "task3:1:2")
	assert.Contains(t, e.state, "task3:2:0")
	assert.Contains(t, e.state, "task3:2:1")
	assert.Contains(t, e.state, "task3:2:2")
	assert.Contains(t, e.state, "task4:0:0")
	assert.Contains(t, e.state, "task4:0:1")
	assert.Contains(t, e.state, "task4:0:2")
	assert.Contains(t, e.state, "task4:1:0")
	assert.Contains(t, e.state, "task4:1:1")
	assert.Contains(t, e.state, "task4:1:2")
	assert.Contains(t, e.state, "task4:2:0")
	assert.Contains(t, e.state, "task4:2:1")
	assert.Contains(t, e.state, "task4:2:2")
	assert.Contains(t, e.state, "task5")
	assert.Contains(t, e.state, "task5")
	assert.Contains(t, e.state, "task5")
	assert.Contains(t, e.state, "task6")
}

func TestEngineOnError(t *testing.T) {
	r := &fakes.FakeRunner{}

	wf := schema.Workflow{
		Tasks: []schema.Task{
			{
				Id: "task1",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Start:      new(true),
						Successors: &[]string{"task2"},
					},
				},
				Outputs: []schema.TaskOutput{
					{Id: "output", Type: schema.OutputTypeArray},
				},
			},
			{
				Id: "task2",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Scatter: &schema.TaskScatter{
							TaskId:   "task1",
							OutputId: "output",
						},
						Successors: &[]string{"task3"},
					},
				},
				Outputs: []schema.TaskOutput{
					{Id: "output", Type: schema.OutputTypeArray},
				},
			},
			{
				Id: "task3",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Scatter: &schema.TaskScatter{
							TaskId:   "task2",
							OutputId: "output",
						},
						Successors: &[]string{"task4"},
					},
				},
			},
			{
				Id: "task4",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Follow:     new("task3"),
						Successors: &[]string{"task5"},
					},
				},
			},
			{
				Id: "task5",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Successors: &[]string{"task6"},
					},
				},
			},
			{
				Id: "task6",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{},
				},
			},
		},
	}

	dag := dag.New(wf)

	taskMap := make(map[string]task.Task)
	for _, t := range wf.Tasks {
		taskMap[t.Id] = task.Task{}
	}

	e := New(
		t.Context(),
		func(task *task.Task, projectName, stackName string) (runner.Runner, error) {
			return r, nil
		},
		dag,
		make(map[string]task.Task),
		config.Config{},
	)

	r.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if r.RunCallCount() == 4 {
			return nil, fmt.Errorf("task failed")
		}

		return map[string]any{
			"output": []any{"1", "2", "3"},
		}, nil
	})

	err := e.Run()
	assert.Error(t, err)

	assert.ErrorIs(t, e.ctx.Err(), context.Canceled)
}
