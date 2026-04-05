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
					"path": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go1.x"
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
					"path": "/path/to/another/resource",
					"successors": [],
					"scatter": {
						"task_id": "task1",
						"output_id": "output1"
					},
					"cloud": "aws",
					"runtime": "go1.x"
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
					"path": "/path/to/resource",
					"successors": ["task2"],
					"scatter": "scatter1",
					"start": true,
					"cloud": "aws",
					"runtime": "go1.x"
				}
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"successors": [],
					"cloud": "aws",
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
					"path": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go1.x"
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
					"path": "/path/to/another/resource",
					"successors": [],
					"scatter": {
						"task_id": "task1",
						"output_id": "output3"
					},
					"cloud": "aws"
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
					"path": "/path/to/resource",
					"successors": ["task2"],
					"cloud": "aws",
					"runtime": "go1.x"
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
					"path": "/path/to/another/resource",
					"successors": [],
					"cloud": "aws"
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
					"path": "/path/to/resource",
					"successors": ["task2"],
					"start": true,
					"cloud": "aws",
					"runtime": "go1.x"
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
					"path": "/path/to/another/resource",
					"successors": [],
					"start": true,
					"cloud": "aws"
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
					"path": "/path/to/resource",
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
					"path": "/path/to/another/resource",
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
