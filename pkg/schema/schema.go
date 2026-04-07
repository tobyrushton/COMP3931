package schema

import (
	_ "embed"
	"errors"
	"strings"

	"github.com/kaptinlin/jsonschema"
)

type Output struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}

type Scatter struct {
	TaskId   string `json:"task_id"`
	OutputId string `json:"output_id"`
}

type TaskConfig struct {
	Type       string   `json:"type"`
	Path       string   `json:"path"`
	Successors []string `json:"successors"`
	Scatter    *Scatter `json:"scatter"`
	Start      bool     `json:"start"`
	Cloud      string   `json:"cloud"`
	Runtime    string   `json:"runtime"`
}

type Config struct {
	Region string `json:"region"`
}

type Task struct {
	Id      string     `json:"id"`
	Config  TaskConfig `json:"config"`
	Outputs []Output   `json:"outputs"`
}

type Schema struct {
	Id     string `json:"id"`
	Tasks  []Task `json:"tasks"`
	Config Config `json:"config"`
}

//go:embed schema.json
var JSONSchema []byte

func NewSchema(schemaToParse []byte) (*Schema, error) {
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(JSONSchema)
	if err != nil {
		return nil, err
	}

	res := schema.ValidateJSON(schemaToParse)
	if res.Valid {
		var s Schema
		err := schema.Unmarshal(&s, schemaToParse)
		if err != nil {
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

func (t *Task) GetPathAndHandler() (string, string) {
	if t.Config.Cloud == "aws" {
		if t.Config.Runtime == "go" {
			return t.Config.Path, "bootstrap"
		} else {
			idx := strings.LastIndex(t.Config.Path, "/")
			if idx != -1 {
				return t.Config.Path[:idx], t.Config.Path[idx+1:]
			}
		}
	}
	return "", ""
}
