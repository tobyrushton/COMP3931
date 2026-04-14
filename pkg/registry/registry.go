package registry

import (
	"errors"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../tests/fakes/registry.go . Registry
type Registry interface {
	DeployContainer(
		ctx *pulumi.Context,
		id string,
		cfg *schema.ContainerConfig,
	) error
	DeployFunction(
		ctx *pulumi.Context,
		archive pulumi.ArchiveInput,
		id string,
		cfg *schema.FunctionConfig,
	) error
	DeployBucket(
		ctx *pulumi.Context,
		id string,
	) error
}

type RegistryFactory func(ctx *pulumi.Context, stack stack.IStack, provider schema.CloudProvider, projectName, stackName, region string) (Registry, error)

func NewRegistry(ctx *pulumi.Context, stack stack.IStack, provider schema.CloudProvider, projectName, stackName, region string) (Registry, error) {
	switch provider {
	case schema.CloudProviderAWS:
		return newAwsRegistry(ctx, stack, projectName, stackName, region)
	case schema.CloudProviderGCP:
		return newGCPRegistry(ctx, stack, projectName, stackName, region)
	default:
		return nil, errors.New("unsupported provider")
	}
}
