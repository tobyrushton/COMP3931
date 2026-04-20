package schema

import (
	_ "embed"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"

	"github.com/kaptinlin/jsonschema"
)

type Workflow struct {
	Id        string                  `json:"id"`
	Config    WorkflowConfig          `json:"config"`
	Tasks     []Task                  `json:"tasks"`
	Container WorkflowContainerConfig `json:"container"`
}

type WorkflowContainerConfig struct {
	CPU    string        `json:"cpu"`
	Cloud  CloudProvider `json:"cloud"`
	Memory int           `json:"memory"`
}

type WorkflowConfig struct {
	Region map[CloudProvider]string `json:"region"`
	Bucket CloudProvider            `json:"bucket"`
}

type Task struct {
	Id      string       `json:"id"`
	Type    TaskType     `json:"type"`
	Config  TaskConfig   `json:"config"`
	Outputs []TaskOutput `json:"outputs"`
	Inputs  []TaskInput  `json:"inputs"`
}

type TaskType string

const (
	TaskTypeFunction  TaskType = "function"
	TaskTypeContainer TaskType = "container"
)

type TaskConfig interface {
	isTaskConfig()
	GetBaseConfig() *BaseConfig
}

type TaskOutput struct {
	Id   string     `json:"id"`
	Type OutputType `json:"type"`
}

type TaskInput struct {
	TaskId   string `json:"task_id"`
	OutputId string `json:"output_id"`
}

type OutputType string

const (
	OutputTypeString  OutputType = "string"
	OutputTypeNumber  OutputType = "number"
	OutputTypeObject  OutputType = "object"
	OutputTypeArray   OutputType = "array"
	OutputTypeBoolean OutputType = "boolean"
	OutputTypeFloat   OutputType = "float"
)

type BaseConfig struct {
	// Required
	Cloud  CloudProvider `json:"cloud"`
	Memory int           `json:"memory"`

	// Optional
	Successors *[]string    `json:"successors,omitempty"`
	Scatter    *TaskScatter `json:"scatter,omitempty"`
	Start      *bool        `json:"start,omitempty"`
	Follow     *string      `json:"follow,omitempty"`
}

type CloudProvider string

const (
	CloudProviderAWS CloudProvider = "aws"
	CloudProviderGCP CloudProvider = "gcp"
)

type TaskScatter struct {
	TaskId   string `json:"task_id"`
	OutputId string `json:"output_id"`
}

type FunctionConfig struct {
	BaseConfig

	Runtime string `json:"runtime"`
	Handler string `json:"handler"`
	Timeout int    `json:"timeout"`
}

func (c *FunctionConfig) isTaskConfig() {}
func (c *FunctionConfig) GetBaseConfig() *BaseConfig {
	return &c.BaseConfig
}

type ContainerConfig struct {
	BaseConfig

	// required
	CPU     string `json:"cpu"`
	Context string `json:"context"`

	// optional
	Dockerfile *string `json:"dockerfile,omitempty"`

	// for overall workflow container config
	DockerImage *string
}

func (c *ContainerConfig) isTaskConfig() {}
func (c *ContainerConfig) GetBaseConfig() *BaseConfig {
	return &c.BaseConfig
}

func (t *Task) UnmarshalJSON(data []byte) error {
	var raw struct {
		Id      string          `json:"id"`
		Type    TaskType        `json:"type"`
		Config  json.RawMessage `json:"config"`
		Outputs []TaskOutput    `json:"outputs"`
		Inputs  []TaskInput     `json:"inputs"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	t.Id = raw.Id
	t.Type = raw.Type
	t.Outputs = raw.Outputs
	t.Inputs = raw.Inputs

	switch raw.Type {
	case TaskTypeFunction:
		var config FunctionConfig
		if err := json.Unmarshal(raw.Config, &config); err != nil {
			return err
		}
		t.Config = &config
	case TaskTypeContainer:
		var config ContainerConfig
		if err := json.Unmarshal(raw.Config, &config); err != nil {
			return err
		}
		t.Config = &config
	default:
		return errors.New("invalid task type: " + string(raw.Type))
	}

	return nil
}

//go:embed schema.json
var JSONSchema []byte

func NewSchema(schemaToParse []byte) (*Workflow, error) {
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(JSONSchema)
	if err != nil {
		return nil, err
	}

	res := schema.ValidateJSON(schemaToParse)
	if res.Valid {
		var s Workflow
		err := schema.Unmarshal(&s, schemaToParse)
		if err != nil {
			return nil, err
		}
		if err := validateRegions(&s); err != nil {
			return nil, err
		}
		if err := validateDAG(&s); err != nil {
			return nil, err
		}
		return &s, nil
	}

	errString := "Schema validation failed: "
	for _, err := range res.Errors {
		errString += err.Error() + "; "
	}
	return nil, errors.New(errString)
}

func (c *FunctionConfig) GetPathAndHandler() (string, string) {
	if c.Cloud == CloudProviderAWS {
		if c.Runtime == "go" {
			return c.Handler, "bootstrap"
		} else {
			idx := strings.LastIndex(c.Handler, "/")
			if idx != -1 {
				return c.Handler[:idx], c.Handler[idx+1:]
			}
		}
	}
	if c.Cloud == CloudProviderGCP {
		return filepath.Dir(c.Handler), filepath.Base(c.Handler)
	}
	return "", ""
}
