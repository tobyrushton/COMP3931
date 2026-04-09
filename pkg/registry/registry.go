package registry

import (
	"errors"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../fakes/registry.go . Registry
type Registry interface {
	DeployContainer(
		ctx *pulumi.Context,
		context, dockerfile, id string,
	) error
	DeployFunction(
		ctx *pulumi.Context,
		archive pulumi.ArchiveInput,
		id, runtime, handler string,
	) error
}

func NewRegistry(ctx *pulumi.Context, provider, projectName, stackName string) (Registry, error) {
	switch provider {
	case "aws":
		return newAwsRegistry(ctx, projectName, stackName)
	default:
		return nil, errors.New("unsupported provider")
	}
}
