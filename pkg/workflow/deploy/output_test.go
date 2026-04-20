package deploy

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

func TestNewTaskOutput(t *testing.T) {
	outputmap := auto.OutputMap{
		"task1_output1": auto.OutputValue{Value: "value1"},
		"task1_output2": auto.OutputValue{Value: "value2"},
		"task2_output1": auto.OutputValue{Value: "value3"},
	}

	taskOutput, err := NewTaskOutput(outputmap, "task1", schema.CloudProviderAWS, schema.TaskTypeFunction)
	assert.NoError(t, err)
	assert.Equal(t, "task1", taskOutput.Id)
	assert.Equal(t, schema.CloudProviderAWS, taskOutput.Cloud)
	assert.Equal(t, schema.TaskTypeFunction, taskOutput.Type)
	assert.Len(t, taskOutput.Outputs, 2)
	assert.Equal(t, "value1", taskOutput.Outputs["task1_output1"])
	assert.Equal(t, "value2", taskOutput.Outputs["task1_output2"])
}

func TestNewTaskOutputNoOutputs(t *testing.T) {
	outputmap := auto.OutputMap{
		"task2_output1": auto.OutputValue{Value: "value3"},
	}

	_, err := NewTaskOutput(outputmap, "task1", schema.CloudProviderAWS, schema.TaskTypeFunction)
	assert.Error(t, err)
	assert.Equal(t, "task task1 has no outputs", err.Error())
}

func TestGetOutput(t *testing.T) {
	outputmap := auto.OutputMap{
		"task1_output1": auto.OutputValue{Value: "value1"},
	}

	taskOutput, err := NewTaskOutput(outputmap, "task1", schema.CloudProviderAWS, schema.TaskTypeFunction)
	assert.NoError(t, err)

	val, ok := taskOutput.GetOutput("task1_output1")
	assert.True(t, ok)
	assert.Equal(t, "value1", val)

	val, ok = taskOutput.GetOutput("nonexistent_output")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestNewBucketOutput(t *testing.T) {
	outputmap := auto.OutputMap{
		"test-test-bucket": auto.OutputValue{Value: "my-bucket"},
	}

	bucketOutput, err := NewBucketOutput(outputmap, schema.CloudProviderAWS, "us-west-1")
	assert.NoError(t, err)
	assert.Equal(t, "my-bucket", bucketOutput.Name)
	assert.Equal(t, "us-west-1", bucketOutput.Region)
	assert.Equal(t, schema.CloudProviderAWS, bucketOutput.Platform)
}

func TestNewBucketOutputNoBucketName(t *testing.T) {
	outputmap := auto.OutputMap{
		"some_other_output": auto.OutputValue{Value: "value"},
	}

	_, err := NewBucketOutput(outputmap, schema.CloudProviderAWS, "us-west-1")
	assert.Error(t, err)
	assert.Equal(t, "bucket name not found in output map", err.Error())
}
