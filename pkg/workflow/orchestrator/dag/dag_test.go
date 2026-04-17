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
						Start: new(true),
					},
				},
			},
			{
				Id: "task2",
				Config: &schema.FunctionConfig{
					BaseConfig: schema.BaseConfig{},
				},
			},
		},
	}

	dag := New(wf)

	assert.Equal(t, "task1", dag.StartId)
	assert.Len(t, dag.Nodes, 2)
	assert.Contains(t, dag.Nodes, "task1")
	assert.Contains(t, dag.Nodes, "task2")
}
