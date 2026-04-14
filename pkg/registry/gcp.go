package registry

import (
	"fmt"

	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudfunctionsv2"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudrun"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/storage"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type GCPRegistry struct {
	projectName string
	stackName   string
	region      string

	functionBucket *storage.Bucket
}

func newGCPRegistry(_ *pulumi.Context, projectName, stackName, region string) (*GCPRegistry, error) {
	return &GCPRegistry{
		projectName: projectName,
		stackName:   stackName,
		region:      region,
	}, nil
}

func (r *GCPRegistry) DeployBucket(ctx *pulumi.Context, id string) error {
	bucket, err := r.deployBucket(ctx, r.fmtNameId(id, "bucket"))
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
	archive pulumi.Archive,
	id string,
	cfg *schema.FunctionConfig,
) error {
	if err := r.initFunctionBucket(ctx); err != nil {
		return err
	}

	// save source code to bucket
	bucketObject, err := storage.NewBucketObject(ctx, r.fmtNameId(id, "zip"), &storage.BucketObjectArgs{
		Bucket: r.functionBucket.Name,
		Source: archive,
		Name:   pulumi.String(fmt.Sprintf("%s.zip", id)),
	})
	if err != nil {
		return err
	}

	_, handler := cfg.GetPathAndHandler()

	// create the function
	function, err := cloudfunctionsv2.NewFunction(ctx, r.fmtNameId(id, "function"), &cloudfunctionsv2.FunctionArgs{
		Location: pulumi.String(r.region),
		BuildConfig: &cloudfunctionsv2.FunctionBuildConfigArgs{
			Runtime:    pulumi.String(cfg.Runtime),
			EntryPoint: pulumi.String(handler),
			Source: &cloudfunctionsv2.FunctionBuildConfigSourceArgs{
				StorageSource: &cloudfunctionsv2.FunctionBuildConfigSourceStorageSourceArgs{
					Bucket: r.functionBucket.Name,
					Object: bucketObject.Name,
				},
			},
		},
		ServiceConfig: &cloudfunctionsv2.FunctionServiceConfigArgs{
			AvailableMemory: pulumi.String(fmt.Sprintf("%dMi", cfg.Memory)),
			TimeoutSeconds:  pulumi.Int(cfg.Timeout),
			IngressSettings: pulumi.String("ALLOW_ALL"),
		},
	})

	// create invoker for function
	_, err = cloudfunctionsv2.NewFunctionIamMember(ctx, r.fmtNameId(id, "invoker"), &cloudfunctionsv2.FunctionIamMemberArgs{
		Project:       function.Project,
		CloudFunction: function.Name,
		Location:      function.Location,
		Role:          pulumi.String("roles/cloudfunctions.invoker"),
		Member:        pulumi.String("allUsers"),
	})

	if err != nil {
		return err
	}

	// create invoker for the cloud run service that is created for the function
	_, err = cloudrun.NewIamMember(ctx, r.fmtNameId(id, "run-invoker"), &cloudrun.IamMemberArgs{
		Project:  function.Project,
		Location: function.Location,
		Service:  function.Name,
		Role:     pulumi.String("roles/run.invoker"),
		Member:   pulumi.String("allUsers"),
	})
	if err != nil {
		return err
	}

	ctx.Export(r.fmtNameId(id, "url"), function.Url)

	return nil
}

func (r *GCPRegistry) deployBucket(ctx *pulumi.Context, name string) (*storage.Bucket, error) {
	return storage.NewBucket(
		ctx,
		name,
		&storage.BucketArgs{
			Location:                 pulumi.String(r.region),
			UniformBucketLevelAccess: pulumi.Bool(true),
		},
	)
}

func (r *GCPRegistry) initFunctionBucket(ctx *pulumi.Context) error {
	if r.functionBucket != nil {
		return nil
	}

	bucket, err := r.deployBucket(ctx, r.fmtName("function-bucket"))
	if err != nil {
		return err
	}

	r.functionBucket = bucket

	return nil
}

func (r *GCPRegistry) fmtNameId(id, name string) string {
	return fmt.Sprintf("%s-%s-%s-%s", r.projectName, r.stackName, id, name)
}

func (r *GCPRegistry) fmtName(name string) string {
	return fmt.Sprintf("%s-%s-%s", r.projectName, r.stackName, name)
}
