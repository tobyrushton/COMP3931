package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

func TestGetOutput(t *testing.T) {
	task := &Task{
		Id:    "task1",
		Type:  "type1",
		Cloud: "cloud1",
		Outputs: map[string]any{
			"task1_output1": "value1",
			"task1_output2": 42,
		},
	}
	val, ok := task.GetOutput("task1_output1")
	assert.True(t, ok)
	assert.Equal(t, "value1", val)

	val, ok = task.GetOutput("nonexistent_output")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestNewTask(t *testing.T) {
	exports := map[string]any{
		"task1-url": "test-url",
		"task1-arn": "test-arn",
	}
	task, err := NewTask(exports, "task1", schema.CloudProviderGCP, schema.TaskTypeFunction)
	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, "task1", task.Id)
	assert.Equal(t, schema.CloudProviderGCP, task.Cloud)
	assert.Equal(t, schema.TaskTypeFunction, task.Type)
	assert.Equal(t, exports, task.Outputs)
}

func TestNewTaskNoOutputs(t *testing.T) {
	exports := map[string]any{
		"task2-url": "test-url",
	}
	task, err := NewTask(exports, "task1", schema.CloudProviderGCP, schema.TaskTypeFunction)
	assert.Error(t, err)
	assert.Nil(t, task)
	assert.Contains(t, err.Error(), "task task1 has no outputs")
}
