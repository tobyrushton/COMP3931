package dag

import (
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
}
