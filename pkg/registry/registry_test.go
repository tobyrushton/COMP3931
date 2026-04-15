package registry

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

// basic mock implementation to create unit tests
// https://pkg.go.dev/github.com/pulumi/pulumi/sdk/v3/go/pulumi#MockResourceMonitor
type mockResourceMonitor int

func (mockResourceMonitor) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	return args.Name + "_id", args.Inputs, nil
}

func (mockResourceMonitor) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return args.Args, nil
}

var _ pulumi.MockResourceMonitor = mockResourceMonitor(0)

func TestNewRegistry(t *testing.T) {
	pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := NewRegistry(ctx, schema.CloudProviderAWS, "test", "test", "us-east-1")
		if err != nil {
			return err
		}
		assert.NotNil(t, r)

		r, err = NewRegistry(ctx, schema.CloudProviderGCP, "test", "test", "europe-west1")
		if err != nil {
			return err
		}
		assert.NotNil(t, r)

		r, err = NewRegistry(ctx, "unsupported", "test", "test", "us-east-1")
		assert.Error(t, err)
		assert.Nil(t, r)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))
}
