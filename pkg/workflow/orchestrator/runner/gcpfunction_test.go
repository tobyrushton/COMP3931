package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/workflow/deploy"
)

func TestNewGCPFunctionRunner(t *testing.T) {
	task := &deploy.TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-url": "https://example.com/function",
		},
	}

	runner, err := NewGCPFunctionRunner(task, "test-project", "test-stack")
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com/function", runner.url)
}

func TestNewGCPFunctionRunnerMissingURL(t *testing.T) {
	task := &deploy.TaskOutput{
		Id:      "test-task",
		Outputs: map[string]any{},
	}

	_, err := NewGCPFunctionRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}

func TestNewGCPFunctionRunnerInvalidURLType(t *testing.T) {
	task := &deploy.TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-url": 123,
		},
	}

	_, err := NewGCPFunctionRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}
