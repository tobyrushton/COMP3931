package app

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/tests/fakes"
)

func TestNewAppNilPaths(t *testing.T) {
	_, err := NewApp(schema.Workflow{}, nil, nil, nil, nil)
	assert.ErrorContains(t, err, "paths cannot be nil")
}

func TestNewAppNilRegistrar(t *testing.T) {
	_, err := NewApp(schema.Workflow{}, &fakes.FakeIPaths{}, nil, nil, nil)
	assert.ErrorContains(t, err, "registrar cannot be nil")
}

func TestNewAppNilBundler(t *testing.T) {
	_, err := NewApp(
		schema.Workflow{},
		&fakes.FakeIPaths{},
		func(ctx *pulumi.Context, provider schema.CloudProvider, projectName, stackName, region string) (registry.Registry, error) {
			return nil, nil
		},
		nil,
		nil,
	)
	assert.ErrorContains(t, err, "bundler cannot be nil")
}

func TestNewAppNilStack(t *testing.T) {
	_, err := NewApp(
		schema.Workflow{},
		&fakes.FakeIPaths{},
		func(ctx *pulumi.Context, provider schema.CloudProvider, projectName, stackName, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error) {
			return "", nil
		},
		nil,
	)
	assert.ErrorContains(t, err, "stack cannot be nil")
}

func TestAppMethods(t *testing.T) {
	s := &fakes.FakeIStack{}
	p := &fakes.FakeIPaths{}

	app, err := NewApp(
		schema.Workflow{
			Id: "test",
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
	assert.NoError(t, err)
	assert.NotNil(t, app)

	p.PulumiReturns("", assert.AnError)
	stack, err := app.GetStack(t.Context(), "test")
	assert.ErrorIs(t, err, assert.AnError)

	p.PulumiReturns("test", nil)
	stack, err = app.GetStack(t.Context(), "test")
	assert.NoError(t, err)
	assert.Same(t, s, stack)

	_, sName, pName, path, _ := s.InitArgsForCall(0)
	assert.Equal(t, "test", sName)
	assert.Equal(t, "test", pName)
	assert.Equal(t, "test", path)
}
