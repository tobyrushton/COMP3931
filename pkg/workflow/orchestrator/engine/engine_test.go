package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/config"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/dag"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
	"github.com/tobyrushton/COMP3931/tests/fakes"
)

func TestEngine(t *testing.T) {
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
				Inputs: []schema.TaskInput{
					{
						TaskId:   "task3",
						OutputId: "output",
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
				Inputs: []schema.TaskInput{
					{
						TaskId:   "task4",
						OutputId: "output",
					},
				},
			},
			{
				Id: "task6",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{},
				},
				Inputs: []schema.TaskInput{
					{
						TaskId:   "task5",
						OutputId: "output",
					},
				},
			},
		},
	}

	dag := dag.New(wf)

	taskMap := make(map[string]task.Task)
	for _, t := range wf.Tasks {
		taskMap[t.Id] = task.Task{
			Id: t.Id,
		}
	}

	scatterRunner := &fakes.FakeRunner{}
	normalRunner := &fakes.FakeRunner{}

	e := New(
		t.Context(),
		func(task *task.Task, projectName, stackName, region string) (runner.Runner, error) {
			if task.Id == "task2" || task.Id == "task3" {
				return scatterRunner, nil
			}
			return normalRunner, nil
		},
		dag,
		taskMap,
		config.Config{},
		slog.Default(),
	)

	scatterRunner.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		time.Sleep(time.Duration(rand.IntN(100) * int(time.Millisecond)))
		if item, ok := m["item"]; ok {
			newItem := item.(int) + 1
			return map[string]any{
				"output": []any{newItem, newItem, newItem},
			}, nil
		}
		return nil, errors.New("no item given to scatter runner")
	})

	normalRunner.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		time.Sleep(time.Duration(rand.IntN(100) * int(time.Millisecond)))
		if output, ok := m["output"]; ok {
			if out, ok := output.(int); ok {
				return map[string]any{
					"output": out + 1,
				}, nil
			}
			if out, ok := output.([]any); ok {
				newOut := 0
				for _, v := range out {
					newOut += v.(int)
				}
				return map[string]any{
					"output": newOut,
				}, nil
			}
		}
		if _, ok := m["item"]; !ok {
			return map[string]any{
				"output": []any{1, 1, 1},
			}, nil
		}
		return nil, nil
	})

	err := e.Run()
	assert.NoError(t, err)
	assert.Len(t, e.state, 24)
	assert.Contains(t, e.state, "task6")
	assert.Equal(t, 82, e.state["task6"]["output"])

	fmt.Printf("state: %v\n", e.state)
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
		func(task *task.Task, projectName, stackName, region string) (runner.Runner, error) {
			return r, nil
		},
		dag,
		make(map[string]task.Task),
		config.Config{},
		slog.Default(),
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
	assert.Len(t, e.state, 3) // ensure we have failed fast
}

func TestEngineNoRunner(t *testing.T) {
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
		func(task *task.Task, projectName, stackName, region string) (runner.Runner, error) {
			return nil, assert.AnError
		},
		dag,
		make(map[string]task.Task),
		config.Config{},
		slog.Default(),
	)

	err := e.Run()
	assert.ErrorIs(t, err, assert.AnError)
}

func TestEngineMultipleDependencies(t *testing.T) {
	wf := schema.Workflow{
		Tasks: []schema.Task{
			{
				Id: "task1",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Start:      new(true),
						Successors: &[]string{"task2", "task3"},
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
						Successors: &[]string{"task4"},
					},
				},
				Outputs: []schema.TaskOutput{
					{Id: "output", Type: schema.OutputTypeNumber},
				},
			},
			{
				Id: "task3",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Successors: &[]string{"task4"},
					},
				},
			},
			{
				Id: "task4",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{
						Follow:     new("task2"),
						Successors: &[]string{"task5"},
					},
				},
				Inputs: []schema.TaskInput{
					{
						TaskId:   "task2",
						OutputId: "output",
					},
					{
						TaskId:   "task3",
						OutputId: "addition",
					},
				},
			},
			{
				Id: "task5",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{},
				},
				Inputs: []schema.TaskInput{
					{
						TaskId:   "task4",
						OutputId: "output",
					},
				},
			},
		},
	}

	t1runner := &fakes.FakeRunner{}
	t2runner := &fakes.FakeRunner{}
	t3runner := &fakes.FakeRunner{}
	t4runner := &fakes.FakeRunner{}
	t5runner := &fakes.FakeRunner{}

	dag := dag.New(wf)

	taskMap := make(map[string]task.Task)
	for _, t := range wf.Tasks {
		taskMap[t.Id] = task.Task{
			Id: t.Id,
		}
	}

	e := New(
		t.Context(),
		func(task *task.Task, projectName, stackName, region string) (runner.Runner, error) {
			switch task.Id {
			case "task1":
				return t1runner, nil
			case "task2":
				return t2runner, nil
			case "task3":
				return t3runner, nil
			case "task4":
				return t4runner, nil
			case "task5":
				return t5runner, nil
			default:
				return nil, fmt.Errorf("no runner for task %s", task.Id)
			}
		},
		dag,
		taskMap,
		config.Config{},
		slog.Default(),
	)

	t1runner.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		time.Sleep(time.Duration(rand.IntN(100) * int(time.Millisecond)))

		return map[string]any{
			"output": []any{1, 1, 1},
		}, nil
	})

	t2runner.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		time.Sleep(time.Duration(rand.IntN(100) * int(time.Millisecond)))
		num, ok := m["item"].(int)
		if !ok {
			return nil, fmt.Errorf("expected number input for task2, got %T", m["output"])
		}
		return map[string]any{
			"output": num + 1,
		}, nil
	})

	t3runner.RunReturns(map[string]any{
		"addition": 10,
	}, nil)

	t3runner.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		time.Sleep(time.Duration(rand.IntN(100) * int(time.Millisecond)))
		return map[string]any{
			"addition": 10,
		}, nil
	})

	t4runner.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		time.Sleep(time.Duration(rand.IntN(100) * int(time.Millisecond)))
		fmt.Println("t4")

		num, ok := m["output"].(int)
		if !ok {
			return nil, fmt.Errorf("expected number input for task4, got %T", m["output"])
		}
		addition, ok := m["addition"].(int)
		if !ok {
			return nil, fmt.Errorf("expected addition input for task4, got %T", m["addition"])
		}
		return map[string]any{
			"output": num + addition,
		}, nil
	})

	t5runner.RunCalls(func(ctx context.Context, m map[string]any) (map[string]any, error) {
		time.Sleep(time.Duration(rand.IntN(100) * int(time.Millisecond)))

		num, ok := m["output"].([]any)
		if !ok {
			return nil, fmt.Errorf("expected array input for task5, got %T", m["output"])
		}
		sum := 0
		for _, n := range num {
			sum += n.(int)
		}
		return map[string]any{
			"output": sum,
		}, nil
	})

	err := e.Run()
	assert.NoError(t, err)
	assert.Len(t, e.state, 9)
	assert.Contains(t, e.state, "task5")
	assert.Equal(t, 36, e.state["task5"]["output"])
}
