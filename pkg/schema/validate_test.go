package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidDAG(t *testing.T) {
	schema := &Schema{
		Tasks: []Task{
			{Id: "task1", Config: TaskConfig{Successors: []string{"task2"}, Start: true}},
			{Id: "task2", Config: TaskConfig{Successors: []string{"task3"}}},
			{Id: "task3", Config: TaskConfig{Successors: []string{}}},
		},
	}

	err := validateDAG(schema)
	assert.Nil(t, err)
}

func TestInvalidDAG(t *testing.T) {
	schema := &Schema{
		Tasks: []Task{
			{Id: "task1", Config: TaskConfig{Successors: []string{"task2"}, Start: true}},
			{Id: "task2", Config: TaskConfig{Successors: []string{"task3"}}},
			{Id: "task3", Config: TaskConfig{Successors: []string{"task1"}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "cycle detected in graph", err.Error())
}

func TestValidDAGWithMultiplePaths(t *testing.T) {
	schema := &Schema{
		Tasks: []Task{
			{Id: "task1", Config: TaskConfig{Successors: []string{"task2", "task3"}, Start: true}},
			{Id: "task2", Config: TaskConfig{Successors: []string{"task4"}}},
			{Id: "task3", Config: TaskConfig{Successors: []string{"task4"}}},
			{Id: "task4", Config: TaskConfig{Successors: []string{}}},
		},
	}

	err := validateDAG(schema)
	assert.Nil(t, err)
}

func TestInvalidDAGWithMultiplePaths(t *testing.T) {
	schema := &Schema{
		Tasks: []Task{
			{Id: "task1", Config: TaskConfig{Successors: []string{"task2", "task3"}, Start: true}},
			{Id: "task2", Config: TaskConfig{Successors: []string{"task4"}}},
			{Id: "task3", Config: TaskConfig{Successors: []string{"task4"}}},
			{Id: "task4", Config: TaskConfig{Successors: []string{"task1"}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "cycle detected in graph", err.Error())
}

func TestInvalidDAGWithUnreachableNode(t *testing.T) {
	schema := &Schema{
		Tasks: []Task{
			{Id: "task1", Config: TaskConfig{Successors: []string{"task2"}, Start: true}},
			{Id: "task2", Config: TaskConfig{Successors: []string{}}},
			{Id: "task3", Config: TaskConfig{Successors: []string{}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "task with no path from start: task3", err.Error())
}
