package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
