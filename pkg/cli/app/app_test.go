package app

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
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
		func(ctx *pulumi.Context, stack stack.IStack, provider schema.CloudProvider, projectName, stackName, region string) (registry.Registry, error) {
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
		func(ctx *pulumi.Context, stack stack.IStack, provider schema.CloudProvider, projectName, stackName, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error) {
			return "", nil
		},
		nil,
	)
	assert.ErrorContains(t, err, "stack cannot be nil")
}

func TestNewApp(t *testing.T) {
	app, err := NewApp(
		schema.Workflow{},
		&fakes.FakeIPaths{},
		func(ctx *pulumi.Context, stack stack.IStack, provider schema.CloudProvider, projectName, stackName, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error) {
			return "", nil
		},
		&fakes.FakeIStack{},
	)
	assert.NoError(t, err)
	assert.NotNil(t, app)
}
