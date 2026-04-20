package registry

import (
	"errors"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../tests/fakes/registry.go . Registry
type Registry interface {
	DeployContainer(
		ctx *pulumi.Context,
		id string,
		cfg *schema.ContainerConfig,
		creds map[string]pulumi.StringOutput,
	) (map[string]pulumi.Output, error)
	DeployFunction(
		ctx *pulumi.Context,
		archive pulumi.Archive,
		id string,
		cfg *schema.FunctionConfig,
		creds map[string]pulumi.StringOutput,
	) (map[string]pulumi.Output, error)
	DeployBucket(
		ctx *pulumi.Context,
		id string,
	) (map[string]pulumi.Output, error)
	GetCredentials(ctx *pulumi.Context) (map[string]pulumi.StringOutput, error)
}

type RegistryFactory func(ctx *pulumi.Context, provider schema.CloudProvider, projectName, stackName, region string) (Registry, error)

func NewRegistry(ctx *pulumi.Context, provider schema.CloudProvider, projectName, stackName, region string) (Registry, error) {
	switch provider {
	case schema.CloudProviderAWS:
		return newAwsRegistry(ctx, projectName, stackName, region)
	case schema.CloudProviderGCP:
		return newGCPRegistry(ctx, projectName, stackName, region)
	default:
		return nil, errors.New("unsupported provider")
	}
}
