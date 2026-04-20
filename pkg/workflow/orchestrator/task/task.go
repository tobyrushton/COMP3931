package task

import (
	"fmt"
	"strings"

	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type Task struct {
	Id      string
	Cloud   schema.CloudProvider
	Type    schema.TaskType
	Outputs map[string]any
}

func (t *Task) GetOutput(key string) (any, bool) {
	value, ok := t.Outputs[key]
	return value, ok
}

func NewTask(exports map[string]any, id string, cloud schema.CloudProvider, taskType schema.TaskType) (*Task, error) {
	outputs := make(map[string]any)
	for key, val := range exports {
		if strings.Contains(key, id) {
			outputs[key] = val
		}
	}

	if len(outputs) == 0 {
		return nil, fmt.Errorf("task %s has no outputs", id)
	}

	return &Task{
		Id:      id,
		Cloud:   cloud,
		Type:    taskType,
		Outputs: outputs,
	}, nil
}
