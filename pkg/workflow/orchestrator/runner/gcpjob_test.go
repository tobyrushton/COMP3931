package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/workflow/deploy"
)

func TestNewGCPJobRunner(t *testing.T) {
	task := &deploy.TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-job": "test-job-name",
		},
	}

	runner, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.NoError(t, err)
	assert.Equal(t, "test-job-name", runner.jobName)
}

func TestNewGCPJobRunnerMissingJobName(t *testing.T) {
	task := &deploy.TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-bus-id": "test-bus-id",
		},
	}

	_, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}

func TestNewGCPJobRunnerInvalidJobNameType(t *testing.T) {
	task := &deploy.TaskOutput{
		Id: "test-task",
		Outputs: map[string]any{
			"test-project-test-stack-test-task-job": 123,
		},
	}

	_, err := NewGCPJobRunner(task, "test-project", "test-stack")
	assert.Error(t, err)
}
