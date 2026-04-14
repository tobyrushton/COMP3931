package registry

import (
	"fmt"

	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/storage"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

type GCPRegistry struct {
	projectName string
	stackName   string
	region      string
}

func newGCPRegistry(ctx *pulumi.Context, stack stack.IStack, projectName, stackName, region string) (*GCPRegistry, error) {
	return &GCPRegistry{
		projectName: projectName,
		stackName:   stackName,
		region:      region,
	}, nil
}

func (r *GCPRegistry) DeployBucket(ctx *pulumi.Context, id string) error {
	bucket, err := storage.NewBucket(
		ctx,
		r.fmtNameId(id, "bucket"),
		&storage.BucketArgs{
			Location:                 pulumi.String(r.region),
			UniformBucketLevelAccess: pulumi.Bool(true),
		},
	)
	if err != nil {
		return err
	}

	ctx.Export(r.fmtNameId(id, "bucket"), bucket.Name)

	return nil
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

func (r *GCPRegistry) fmtNameId(id, name string) string {
	return fmt.Sprintf("%s-%s-%s-%s", r.projectName, r.stackName, id, name)
}

func (r *GCPRegistry) fmtName(name string) string {
	return fmt.Sprintf("%s-%s-%s", r.projectName, r.stackName, name)
}
