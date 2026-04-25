package main

import (
	"fmt"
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
	t.Setenv("SCHEMA", `{"id":"hyperparameter-tuning","config":{"region":{"aws":"eu-west-2"},"bucket":"aws","container":{"cpu":"256","cloud":"aws","memory":512}},"tasks":[{"id":"gather-data","type":"container","config":{"cloud":"aws","memory":2048,"successors":["generate-combinations"],"start":true,"cpu":"1024","context":"./program/gather-data","DockerImage":null},"outputs":null,"inputs":null},{"id":"generate-combinations","type":"function","config":{"cloud":"aws","memory":128,"successors":["train"],"runtime":"python3.14","handler":"./program/generate-combinations/handler.handler","timeout":5},"outputs":[{"id":"combinations","type":"array"}],"inputs":null},{"id":"train","type":"container","config":{"cloud":"aws","memory":2048,"successors":["gather-results"],"cpu":"1024","context":"./program/train","DockerImage":null},"outputs":[{"id":"results","type":"object"}],"inputs":null},{"id":"gather-results","type":"function","config":{"cloud":"aws","memory":128,"successors":["evaluate"],"runtime":"python3.14","handler":"./program/gather-results/handler.handler","timeout":5},"outputs":[{"id":"score","type":"float"},{"id":"params","type":"object"},{"id":"modelKey","type":"string"}],"inputs":[{"task_id":"train","output_id":"result"}]},{"id":"evaluate","type":"container","config":{"cloud":"aws","memory":2048,"cpu":"1024","context":"./program/train","DockerImage":null},"outputs":null,"inputs":[{"task_id":"gather-results","output_id":"modelKey"}]}]}`)
	t.Setenv("STACK_NAME", "default")
	t.Setenv("EXPORTS", `{"hyperparameter-tuning-default-evaluate-cluster-arn":"arn:aws:ecs:eu-west-2:975050181581:cluster/hyperparameter-tuning-default-cluster","hyperparameter-tuning-default-evaluate-sg":"sg-0211825ab9e326cb5","hyperparameter-tuning-default-evaluate-subnets":"[\"subnet-044772c9161895a6f\",\"subnet-07b8b034011e96160\",\"subnet-0ee5895fd46fbe9be\"]","hyperparameter-tuning-default-evaluate-task-arn":"arn:aws:ecs:eu-west-2:975050181581:task-definition/fargate-task-definition:142","hyperparameter-tuning-default-gather-data-cluster-arn":"arn:aws:ecs:eu-west-2:975050181581:cluster/hyperparameter-tuning-default-cluster","hyperparameter-tuning-default-gather-data-sg":"sg-0211825ab9e326cb5","hyperparameter-tuning-default-gather-data-subnets":"[\"subnet-044772c9161895a6f\",\"subnet-07b8b034011e96160\",\"subnet-0ee5895fd46fbe9be\"]","hyperparameter-tuning-default-gather-data-task-arn":"arn:aws:ecs:eu-west-2:975050181581:task-definition/fargate-task-definition:140","hyperparameter-tuning-default-gather-results":"arn:aws:lambda:eu-west-2:975050181581:function:hyperparameter-tuning-default-gather-results","hyperparameter-tuning-default-generate-combinations":"arn:aws:lambda:eu-west-2:975050181581:function:hyperparameter-tuning-default-generate-combinations","hyperparameter-tuning-default-train-cluster-arn":"arn:aws:ecs:eu-west-2:975050181581:cluster/hyperparameter-tuning-default-cluster","hyperparameter-tuning-default-train-sg":"sg-0211825ab9e326cb5","hyperparameter-tuning-default-train-subnets":"[\"subnet-044772c9161895a6f\",\"subnet-07b8b034011e96160\",\"subnet-0ee5895fd46fbe9be\"]","hyperparameter-tuning-default-train-task-arn":"arn:aws:ecs:eu-west-2:975050181581:task-definition/fargate-task-definition:141","hyperparameter-tuning-default-workflow-bucket":"hyperparameter-tuning-default-workflow-bucket"}`)
	out, err = cmd.CombinedOutput()
	// assert.Error(t, err) // the engine will error as tasks aren't complete
	// assert.NotContains(t, string(out), "Failed to create task")
	fmt.Print(string(out))
}
