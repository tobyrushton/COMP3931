package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewGCPJobRunner(t *testing.T) {
	task := &TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-bus-id": "test-bus-id",
			"test-project-test-stack-test-task-job":    "test-job-name",
		},
	}

	runner, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.NoError(t, err)
	assert.Equal(t, "test-bus-id", runner.busId)
	assert.Equal(t, "test-job-name", runner.jobName)
}

func TestNewGCPJobRunnerMissingBusId(t *testing.T) {
	task := &TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-job": "test-job-name",
		},
	}

	_, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}

func TestNewGCPJobRunnerInvalidBusIdType(t *testing.T) {
	task := &TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-bus-id": 123,
			"test-project-test-stack-test-task-job":    "test-job-name",
		},
	}

	_, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}

func TestNewGCPJobRunnerMissingJobName(t *testing.T) {
	task := &TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-bus-id": "test-bus-id",
		},
	}

	_, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}

func TestNewGCPJobRunnerInvalidJobNameType(t *testing.T) {
	task := &TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-bus-id": "test-bus-id",
			"test-project-test-stack-test-task-job":    123,
		},
	}

	_, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}
