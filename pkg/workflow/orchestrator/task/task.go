package task

import "github.com/tobyrushton/COMP3931/pkg/schema"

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
