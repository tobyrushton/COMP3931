package deploy

import (
	"fmt"
	"strings"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type TaskOutput struct {
	Id      string
	Cloud   schema.CloudProvider
	Type    schema.TaskType
	Outputs map[string]any
}

type BucketOutput struct {
	Name     string               `json:"name"`
	Region   string               `json:"region"`
	Platform schema.CloudProvider `json:"platform"`
}

func (o *TaskOutput) GetOutput(key string) (any, bool) {
	val, ok := o.Outputs[key]
	return val, ok
}

type OutputMap map[string]TaskOutput

func NewTaskOutput(outputmap auto.OutputMap, id string, cloud schema.CloudProvider, taskType schema.TaskType) (*TaskOutput, error) {
	outputs := make(map[string]any)
	for key, val := range outputmap {
		if strings.Contains(key, id) {
			outputs[key] = val.Value
		}
	}

	if len(outputs) == 0 {
		return nil, fmt.Errorf("task %s has no outputs", id)
	}

	return &TaskOutput{
		Id:      id,
		Cloud:   cloud,
		Type:    taskType,
		Outputs: outputs,
	}, nil
}

func NewBucketOutput(outputmap auto.OutputMap, cloud schema.CloudProvider, region string) (*BucketOutput, error) {
	bucketName := ""
	for key, val := range outputmap {
		if strings.Contains(key, "bucket") {
			bucketName = val.Value.(string)
			break
		}
	}

	if bucketName == "" {
		return nil, fmt.Errorf("bucket name not found in output map")
	}
	return &BucketOutput{
		Name:     bucketName,
		Region:   region,
		Platform: cloud,
	}, nil
}
