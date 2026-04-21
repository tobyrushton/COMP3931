package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

func TestNewLambdaRunner(t *testing.T) {
	task := &task.Task{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task": "task-arn",
		},
	}

	runner, err := NewLambdaRunner(task, "test-project", "test-stack", "eu-west-2")
	assert.NoError(t, err)
	assert.Equal(t, "task-arn", runner.arn)
}

func TestNewLambdaRunnerNoARN(t *testing.T) {
	task := &task.Task{
		Id:      "test-task",
		Outputs: map[string]any{},
	}

	_, err := NewLambdaRunner(task, "test-project", "test-stack", "eu-west-2")
	assert.Error(t, err)
}

func TestNewLambdaRunnerInvalidARNType(t *testing.T) {
	task := &task.Task{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task": 123,
		},
	}

	_, err := NewLambdaRunner(task, "test-project", "test-stack", "eu-west-2")
	assert.Error(t, err)
}
