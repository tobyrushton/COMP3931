package main

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSchemaRetrieval(t *testing.T) {
	cmd := exec.Command("go", "run", "main.go")
	out, err := cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "SCHEMA environment variable is not set")

	// to re-get std output we have to redfine the command
	cmd = exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", "``")
	out, err = cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "Failed to unmarshal SCHEMA environment variable")

	cmd = exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", "{}")
	out, err = cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "STACK_NAME environment variable is not set")
}

func TestStackNameRetrieval(t *testing.T) {
	cmd := exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", "{}")
	out, err := cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "STACK_NAME environment variable is not set")

	cmd = exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", "{}")
	t.Setenv("STACK_NAME", "test-stack")
	out, err = cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "EXPORTS environment variable is not set")
}

func TestExportsRetrieval(t *testing.T) {
	cmd := exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", "{}")
	t.Setenv("STACK_NAME", "test-stack")
	out, err := cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "EXPORTS environment variable is not set")

	cmd = exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", "{}")
	t.Setenv("STACK_NAME", "test-stack")
	t.Setenv("EXPORTS", "``")
	out, err = cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "Failed to unmarshal EXPORTS environment variable")

	cmd = exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", "{}")
	t.Setenv("STACK_NAME", "test-stack")
	t.Setenv("EXPORTS", "{}")
	out, err = cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "Failed to create bucket input")
}

func TestBucketInputCreation(t *testing.T) {
	cmd := exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", `{"config":{"bucket":"test-bucket","region":{"test-bucket":"us-west-1"}}, "tasks":[]}`)
	t.Setenv("STACK_NAME", "test-stack")
	t.Setenv("EXPORTS", `{"buck":"bucket-key"}`)
	out, err := cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "Failed to create bucket input")

	cmd = exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", `{"config":{"bucket":"test-bucket","region":{"test-bucket":"us-west-1"}}, "tasks":[{ "id":"task1","type":"function","config":{"cloud":"aws"}}]}`)
	t.Setenv("STACK_NAME", "test-stack")
	t.Setenv("EXPORTS", `{"bucket":"test-bucket"}`)
	out, err = cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "Failed to create task")
}

func TestTaskCreation(t *testing.T) {
	cmd := exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", `{"config":{"bucket":"test-bucket","region":{"test-bucket":"us-west-1"}}, "tasks":[{ "id":"task1","type":"function","config":{"cloud":"aws"}}]}`)
	t.Setenv("STACK_NAME", "test-stack")
	t.Setenv("EXPORTS", `{"bucket":"test-bucket"}`)
	out, err := cmd.CombinedOutput()
	assert.Error(t, err)
	assert.Contains(t, string(out), "Failed to create task")

	cmd = exec.Command("go", "run", "main.go")
	t.Setenv("SCHEMA", `{"config":{"bucket":"test-bucket","region":{"test-bucket":"us-west-1"}}, "tasks":[{ "id":"task1","type":"function","config":{"cloud":"aws"}}]}`)
	t.Setenv("STACK_NAME", "test-stack")
	t.Setenv("EXPORTS", `{"task1-output":"value1"}`)
	out, err = cmd.CombinedOutput()
	assert.Error(t, err) // the engine will error as tasks aren't complete
	assert.NotContains(t, string(out), "Failed to create task")
}
