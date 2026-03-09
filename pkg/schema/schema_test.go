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
					"scatter": "scatter1"
				}
			},
			{
				"id": "task2",
				"config": {
					"type": "container",
					"path": "/path/to/another/resource",
					"successors": [],
					"scatter": "scatter2"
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
					"scatter": "scatter1"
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
