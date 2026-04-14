package registry

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type GCPRegistry struct {
}

func newGCPRegistry(ctx *pulumi.Context, projectName, stackName string) (*GCPRegistry, error) {
	return &GCPRegistry{}, nil
}

func (r *GCPRegistry) DeployContainer(
	ctx *pulumi.Context,
	id string,
	cfg *schema.ContainerConfig,
) error {
	return nil
}

func (r *GCPRegistry) DeployFunction(
	ctx *pulumi.Context,
	archive pulumi.ArchiveInput,
	id string,
	cfg *schema.FunctionConfig,
) error {
	return nil
}
