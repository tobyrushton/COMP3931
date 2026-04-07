//go:build integration
// +build integration

package deploy_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

func TestDeploy(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	err = os.Mkdir(cwd+"/.workflow", 0755)
	assert.NoError(t, err)
	err = os.Mkdir(cwd+"/.workflow/pulumi", 0755)
	assert.NoError(t, err)
	defer os.RemoveAll(cwd + "/.workflow")

	stack := stack.NewStack()

	wd, err := workflow.NewWorkflowDeployer(
		t.Context(),
		schema.Schema{
			Id: "test-deploy",
			Tasks: []schema.Task{
				{
					Id: "task1",
					Config: schema.TaskConfig{
						Cloud:      "aws",
						Runtime:    "go",
						Successors: []string{"task2"},
						Start:      true,
						Path:       cwd + "/program",
					},
				}, {
					Id: "task2",
					Config: schema.TaskConfig{
						Cloud:      "aws",
						Runtime:    "python3.14",
						Successors: []string{},
						Start:      false,
						Path:       cwd + "/program",
					},
				},
			},
		},
		stack,
		registry.NewRegistry,
		bundler.Bundle,
		cwd+"/.workflow",
		"test",
	)
	assert.NoError(t, err)

	err = wd.Deploy(t.Context())
	assert.NoError(t, err)

	err = wd.Destroy(t.Context())
	assert.NoError(t, err)
}
