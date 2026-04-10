package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidSchema(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go",
					"memory": 128,
					"timeout": 10
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"scatter": {
						"task_id": "task1",
						"output_id": "output1"
					},
					"cloud": "aws",
					"memory": 512,
					"cpu": "256"
				}
			}
		]
	}`)

	s, err := NewSchema(schemaJSON)
	assert.Nil(t, err)
	assert.NotNil(t, s)
}

func TestInvalidSchema(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"scatter": "scatter1",
					"start": true,
					"cloud": "aws",
					"runtime": "go",
					"memory": 128,
					"timeout": 10
				}
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"successors": [],
					"cloud": "aws",
					"memory": 512,
					"cpu": "256"
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "Schema validation failed")
}

func TestInvalidScatter(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go",
					"memory": 128,
					"timeout": 10
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"scatter": {
						"task_id": "task1",
						"output_id": "output3"
					},
					"cloud": "aws",
					"memory": 512,
					"cpu": "256"
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "scatter output does not exist")
}

func TestInvalidStart(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"cloud": "aws",
					"runtime": "go",
					"memory": 128,
					"timeout": 10
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"cloud": "aws",
					"memory": 512,
					"cpu": "256"
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "no start task found")
}

func TestMultipleStartTasks(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go",
					"memory": 128,
					"timeout": 10
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"start": true,
					"cloud": "aws",
					"memory": 512,
					"cpu": "256"
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "multiple start tasks found")
}

func TestInvalidRuntime(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "invalid_runtime"
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"cloud": "aws"
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "roperty 'tasks' does not match the schema")
}

func TestInvalidMemory(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go",
					"memory": -128,
					"timeout": 10
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"cloud": "aws",
					"memory": -512,
					"cpu": "256"
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "Property 'tasks' does not match the schema")
}

func TestInvalidCpu(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go",
					"memory": 128,
					"timeout": 10
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"cloud": "aws",
					"memory": 512,
					"cpu": ""
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "Property 'tasks' does not match the schema")
}

func TestInvalidTimeout(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"config": {
			"region": "eu-west-1"
		},
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"handler": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go",
					"memory": 128,
					"timeout": -10
				},
				"outputs": [{
					"id": "output1",
					"type": "array"
				}]
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"context": "/path/to/another/resource",
					"successors": [],
					"cloud": "aws",
					"memory": 512,
					"cpu": "256"
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "Property 'tasks' does not match the schema")
}

func TestGetCorrectPathAndHandler(t *testing.T) {
	task := Task{
		Id: "task1",
		Config: TaskConfig{
			Cloud:   "aws",
			Runtime: "go",
			Path:    "./task1",
		},
	}

	path, handler := task.GetPathAndHandler()
	assert.Equal(t, "./task1", path)
	assert.Equal(t, "bootstrap", handler)

	task.Config.Runtime = "python3.14"
	task.Config.Path = "./task2/handler.handler"

	path, handler = task.GetPathAndHandler()
	assert.Equal(t, "./task2", path)
	assert.Equal(t, "handler.handler", handler)

	task.Config.Runtime = "nodejs24.x"
	task.Config.Path = "./task2/handler.handler"

	path, handler = task.GetPathAndHandler()
	assert.Equal(t, "./task2", path)
	assert.Equal(t, "handler.handler", handler)
}
