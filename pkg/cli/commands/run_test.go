package commands

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/tests/fakes"
)

func TestRunCmdNoApp(t *testing.T) {
	cmd := NewRunCmd(func() *app.App {
		return nil
	})

	err := cmd.RunE(cmd, []string{})
	assert.Error(t, err)
}

func TestRunCmd(t *testing.T) {
	p := &fakes.FakeIPaths{}
	s := &fakes.FakeIStack{}

	cmd := NewRunCmd(func() *app.App {
		app, _ := app.NewApp(
			schema.Workflow{
				Config: schema.WorkflowConfig{
					Container: schema.WorkflowContainerConfig{
						Cloud: schema.CloudProviderAWS,
					},
				},
			},
			p,
			func(ctx *pulumi.Context, provider schema.CloudProvider, projectName, stackName, region string) (registry.Registry, error) {
				return nil, nil
			},
			func(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error) {
				return "", nil
			},
			s,
		)
		return app
	})

	p.PulumiReturns("", assert.AnError)
	err := cmd.RunE(cmd, []string{})
	assert.ErrorIs(t, err, assert.AnError)

	p.PulumiReturns("path", nil)
	s.InitReturns(nil)
	s.GetOutputsReturns(nil, assert.AnError)
	err = cmd.RunE(cmd, []string{})
	assert.ErrorIs(t, err, assert.AnError)

	s.GetOutputsReturns(auto.OutputMap{
		"engine-url": auto.OutputValue{Value: "engine-url-value"},
	}, nil)
	err = cmd.RunE(cmd, []string{})
	// we should find an error as we have given an invalid output key for the runner
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "output not found for task engine")
}
