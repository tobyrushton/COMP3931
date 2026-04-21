package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

func TestNewFargateRunner(t *testing.T) {
	task := &task.Task{
		Id: "test-task",
		Outputs: map[string]interface{}{
			"test-project-test-stack-test-task-task-arn":    "task-arn",
			"test-project-test-stack-test-task-cluster-arn": "task-cluster",
			"test-project-test-stack-test-task-subnets":     []interface{}{"subnet-1", "subnet-2"},
			"test-project-test-stack-test-task-sg":          "task-sg",
		},
	}

	runner, err := NewFargateRunner(task, "test-project", "test-stack", "eu-west-2")
	assert.NoError(t, err)

	assert.Equal(t, runner.taskArn, "task-arn")
	assert.Equal(t, runner.clusterArn, "task-cluster")

	assert.Equal(t, 2, len(runner.subnets))
	expectedSubnets := []string{"subnet-1", "subnet-2"}
	for i, subnet := range expectedSubnets {
		assert.Equal(t, subnet, runner.subnets[i])
	}
	assert.Equal(t, runner.sgId, "task-sg")
}

func TestNewFargateRunnerMissingTaskArn(t *testing.T) {
	task := &task.Task{
		Id: "test-task",
		Outputs: map[string]interface{}{
			"test-project-test-stack-test-task-cluster-arn": "task-cluster",
			"test-project-test-stack-test-task-subnets":     []interface{}{"subnet-1", "subnet-2"},
			"test-project-test-stack-test-task-sg":          "task-sg",
		},
	}

	_, err := NewFargateRunner(task, "test-project", "test-stack", "eu-west-2")
	assert.Error(t, err)
}

func TestNewFargateRunnerInvalidSubnets(t *testing.T) {
	task := &task.Task{
		Id: "test-task",
		Outputs: map[string]interface{}{
			"test-project-test-stack-test-task-task-arn":    "task-arn",
			"test-project-test-stack-test-task-cluster-arn": "task-cluster",
			"test-project-test-stack-test-task-subnets":     "not-a-slice",
			"test-project-test-stack-test-task-sg":          "task-sg",
		},
	}

	_, err := NewFargateRunner(task, "test-project", "test-stack", "eu-west-2")
	assert.Error(t, err)
}

func TestNewFargateRunnerNonStringSubnet(t *testing.T) {
	task := &task.Task{
		Id: "test-task",
		Outputs: map[string]interface{}{
			"test-project-test-stack-test-task-task-arn":    "task-arn",
			"test-project-test-stack-test-task-cluster-arn": "task-cluster",
			"test-project-test-stack-test-task-subnets":     []interface{}{"subnet-1", 123},
			"test-project-test-stack-test-task-sg":          "task-sg",
		},
	}

	_, err := NewFargateRunner(task, "test-project", "test-stack", "eu-west-2")
	assert.Error(t, err)
}
