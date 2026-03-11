package registry

import (
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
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
