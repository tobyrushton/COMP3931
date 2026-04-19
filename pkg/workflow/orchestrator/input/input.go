package input

import (
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

type Input struct {
	Schema schema.Workflow `json:"schema"`
	Tasks  []task.Task     `json:"tasks"`
	Bucket Bucket          `json:"bucket"`
}

type Bucket struct {
	Name     string               `json:"name"`
	Region   string               `json:"region"`
	Platform schema.CloudProvider `json:"platform"`
}
