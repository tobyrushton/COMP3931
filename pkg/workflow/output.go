package workflow

import (
	"fmt"
	"strings"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
)

type TaskOutput struct {
	Id      string
	Cloud   string
	Type    string
	Outputs map[string]any
}

func (o *TaskOutput) GetOutput(key string) (any, bool) {
	val, ok := o.Outputs[key]
	return val, ok
}

type OutputMap map[string]TaskOutput

func NewTaskOutput(outputmap auto.OutputMap, id, cloud, typ string) (*TaskOutput, error) {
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
		Type:    typ,
		Outputs: outputs,
	}, nil
}
