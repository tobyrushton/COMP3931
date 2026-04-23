package dag

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

func TestNewDag(t *testing.T) {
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
					BaseConfig: schema.BaseConfig{},
				},
			},
		},
	}

	dag := New(wf)

	assert.Equal(t, "task1", dag.StartId)
	assert.Len(t, dag.Nodes, 5)
	assert.Contains(t, dag.Nodes, "task1")
	assert.Contains(t, dag.Nodes, "task2")
	assert.Contains(t, dag.Nodes, "task3")
	assert.Contains(t, dag.Nodes, "task4")
	assert.Contains(t, dag.Nodes, "task5")

	assert.Equal(t, 0, dag.Nodes["task1"].ScatterDepth)
	assert.Equal(t, 1, dag.Nodes["task2"].ScatterDepth)
	assert.Equal(t, 2, dag.Nodes["task3"].ScatterDepth)
	assert.Equal(t, 2, dag.Nodes["task4"].ScatterDepth)
	assert.Equal(t, 0, dag.Nodes["task5"].ScatterDepth)
	assert.Equal(t, "task4", dag.Nodes["task5"].CollectFrom)
}

func TestNewDagWithNestedCollect(t *testing.T) {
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
						Successors: &[]string{"task5"},
						Scatter: &schema.TaskScatter{
							TaskId:   "task1",
							OutputId: "output",
						},
					},
				},
			},
			{
				Id: "task5",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{},
				},
			},
		},
	}

	dag := New(wf)

	assert.Equal(t, "task1", dag.StartId)
	assert.Len(t, dag.Nodes, 5)
	assert.Contains(t, dag.Nodes, "task1")
	assert.Contains(t, dag.Nodes, "task2")
	assert.Contains(t, dag.Nodes, "task3")
	assert.Contains(t, dag.Nodes, "task4")
	assert.Contains(t, dag.Nodes, "task5")

	assert.Equal(t, 0, dag.Nodes["task1"].ScatterDepth)
	assert.Equal(t, 1, dag.Nodes["task2"].ScatterDepth)
	assert.Equal(t, 2, dag.Nodes["task3"].ScatterDepth)
	assert.Equal(t, 1, dag.Nodes["task4"].ScatterDepth)
	assert.Equal(t, 0, dag.Nodes["task5"].ScatterDepth)
	assert.Equal(t, "task4", dag.Nodes["task5"].CollectFrom)
}

func TestNewDagMultipleDependencies(t *testing.T) {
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
						Follow:     new("task4"),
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

	dag := New(wf)

	for _, node := range dag.Nodes {
		fmt.Printf("%+v\n", node)
	}

	assert.Equal(t, "task1", dag.StartId)

	assert.Len(t, dag.Nodes, 5)
	assert.Contains(t, dag.Nodes, "task1")
	assert.Contains(t, dag.Nodes, "task2")
	assert.Contains(t, dag.Nodes, "task3")
	assert.Contains(t, dag.Nodes, "task4")
	assert.Contains(t, dag.Nodes, "task5")

	assert.Equal(t, 0, dag.Nodes["task1"].ScatterDepth)
	assert.Equal(t, 1, dag.Nodes["task2"].ScatterDepth)
	assert.Equal(t, 0, dag.Nodes["task3"].ScatterDepth)
	assert.Equal(t, 1, dag.Nodes["task4"].ScatterDepth)
	assert.Equal(t, 0, dag.Nodes["task5"].ScatterDepth)
	assert.Equal(t, "task4", dag.Nodes["task5"].CollectFrom)
}
