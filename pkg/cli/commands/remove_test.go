package commands

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/tests/fakes"
)

func TestRemoveCmdNoApp(t *testing.T) {
	cmd := NewRemoveCmd(func() *app.App {
		return nil
	})

	err := cmd.RunE(cmd, []string{})
	assert.Error(t, err)
}

func TestRemoveCmd(t *testing.T) {
	s := &fakes.FakeIStack{}
	p := &fakes.FakeIPaths{}

	cmd := NewRemoveCmd(func() *app.App {
		app, _ := app.NewApp(
			schema.Workflow{},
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

	s.InitReturns(assert.AnError)
	err := cmd.RunE(cmd, []string{})
	assert.ErrorIs(t, err, assert.AnError)

	s.InitReturns(nil)
	s.RemoveStackReturns(assert.AnError)
	err = cmd.RunE(cmd, []string{})
	assert.ErrorIs(t, err, assert.AnError)

	s.RemoveStackReturns(nil)
	err = cmd.RunE(cmd, []string{})
	assert.NoError(t, err)
}
