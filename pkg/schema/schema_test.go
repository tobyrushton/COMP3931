package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidSchema(t *testing.T) {
	schemaJSON := []byte(`{
		"id": "test_schema",
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"path": "/path/to/resource",
					"successors": ["task2"],
					"start": true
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
					}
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
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"path": "/path/to/resource",
					"successors": ["task2"],
					"scatter": "scatter1",
					"start": true
				}
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"successors": []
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
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"path": "/path/to/resource",
					"successors": ["task2"],
					"start": true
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
					}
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
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"path": "/path/to/resource",
					"successors": ["task2"]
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
					"successors": []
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
		"tasks": [
			{
				"id": "task1",
				"config": {
					"type": "function",
					"path": "/path/to/resource",
					"successors": ["task2"],
					"start": true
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
					"start": true
				}
			}
		]
	}`)

	schema, err := NewSchema(schemaJSON)
	assert.Nil(t, schema)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "multiple start tasks found")
}
