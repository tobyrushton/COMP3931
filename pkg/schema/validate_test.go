package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	boolTrue = true
)

func TestValidDAG(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task2"}, Start: &boolTrue}}},
			{Id: "task2", Config: &ContainerConfig{BaseConfig: BaseConfig{Successors: &[]string{"task3"}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{}}}},
		},
	}

	err := validateDAG(schema)
	assert.Nil(t, err)
}

func TestInvalidDAG(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task2"}, Start: &boolTrue}}},
			{Id: "task2", Config: &ContainerConfig{BaseConfig: BaseConfig{Successors: &[]string{"task3"}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task1"}}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "cycle detected in graph", err.Error())
}

func TestValidDAGWithMultiplePaths(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task2", "task3"}, Start: &boolTrue}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task4"}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task4"}}}},
			{Id: "task4", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{}}}},
		},
	}

	err := validateDAG(schema)
	assert.Nil(t, err)
}

func TestInvalidDAGWithMultiplePaths(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task2", "task3"}, Start: &boolTrue}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task4"}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task4"}}}},
			{Id: "task4", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task1"}}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "cycle detected in graph", err.Error())
}

func TestInvalidDAGWithUnreachableNode(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task2"}, Start: &boolTrue}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{}}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "task with no path from start: task3", err.Error())
}

func TestValidRegions(t *testing.T) {
	schema := &Workflow{
		Config: WorkflowConfig{
			Region: map[CloudProvider]string{
				CloudProviderAWS: "eu-west-1",
				CloudProviderGCP: "europe-west1",
			},
		},
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Cloud: CloudProviderAWS, Memory: 128, Start: &boolTrue}}},
			{Id: "task2", Config: &ContainerConfig{BaseConfig: BaseConfig{Cloud: CloudProviderGCP, Memory: 512}}},
		},
	}

	err := validateRegions(schema)
	assert.Nil(t, err)
}

func TestInvalidRegions(t *testing.T) {
	schema := &Workflow{
		Config: WorkflowConfig{
			Region: map[CloudProvider]string{
				CloudProviderAWS: "eu-west-1",
			},
		},
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Cloud: CloudProviderAWS, Memory: 128, Start: &boolTrue}}},
			{Id: "task2", Config: &ContainerConfig{BaseConfig: BaseConfig{Cloud: CloudProviderGCP, Memory: 512}}},
		},
	}

	err := validateRegions(schema)
	assert.Error(t, err)
}

func TestValidFollow(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Start: &boolTrue, Successors: &[]string{"task2"}}}, Outputs: []TaskOutput{{Id: "buckets", Type: OutputTypeArray}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Scatter: &TaskScatter{TaskId: "task1", OutputId: "buckets"}, Successors: &[]string{"task3"}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Follow: new("task2")}}},
		},
	}

	err := validateDAG(schema)
	assert.Nil(t, err)
}

func TestInvalidFollowNotExist(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Start: &boolTrue, Successors: &[]string{"task2"}}}, Outputs: []TaskOutput{{Id: "buckets", Type: OutputTypeArray}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Scatter: &TaskScatter{TaskId: "task1", OutputId: "buckets"}, Successors: &[]string{"task3"}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Follow: new("task4")}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "follow task does not exist: task4", err.Error())
}

func TestInvalidFollowNotScatter(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Start: &boolTrue, Successors: &[]string{"task2"}}}, Outputs: []TaskOutput{{Id: "buckets", Type: OutputTypeArray}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task3"}}}},
			{Id: "task3", Config: &FunctionConfig{BaseConfig: BaseConfig{Follow: new("task2")}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "follow task must be a scatter: task2", err.Error())
}

func TestInvalidSuccessorDoesNotExist(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Start: &boolTrue, Successors: &[]string{"task2"}}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Successors: &[]string{"task3"}}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "successor task does not exist: task3", err.Error())
}

func TestScatterTaskWithNonArrayOutput(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Start: &boolTrue, Successors: &[]string{"task2"}}}, Outputs: []TaskOutput{{Id: "bucket", Type: OutputTypeString}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Scatter: &TaskScatter{TaskId: "task1", OutputId: "bucket"}, Successors: &[]string{"task3"}}}},
			{Id: "task3", Config: &FunctionConfig{}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "scatter output must be of type array: bucket", err.Error())
}

func TestScatterTaskDoesNotExist(t *testing.T) {
	schema := &Workflow{
		Tasks: []Task{
			{Id: "task1", Config: &FunctionConfig{BaseConfig: BaseConfig{Start: &boolTrue, Successors: &[]string{"task2"}}}, Outputs: []TaskOutput{{Id: "buckets", Type: OutputTypeArray}}},
			{Id: "task2", Config: &FunctionConfig{BaseConfig: BaseConfig{Scatter: &TaskScatter{TaskId: "task3", OutputId: "buckets"}, Successors: &[]string{"task4"}}}},
		},
	}

	err := validateDAG(schema)
	assert.NotNil(t, err)
	assert.Equal(t, "scatter task does not exist: task3", err.Error())
}
