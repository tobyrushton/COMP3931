package registry

import (
	"errors"
	"fmt"
	"os"

	"github.com/pulumi/pulumi-command/sdk/go/command/local"
	"github.com/pulumi/pulumi-docker/sdk/v4/go/docker"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/artifactregistry"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudfunctionsv2"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudrun"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudrunv2"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/eventarc"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/organizations"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/projects"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/serviceaccount"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/storage"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type GCPRegistry struct {
	projectName string
	stackName   string
	region      string

	functionBucket *storage.Bucket
	repo           *artifactregistry.Repository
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
	if err := r.initArtifcatRegistry(ctx); err != nil {
		return err
	}

	project, err := organizations.LookupProject(ctx, &organizations.LookupProjectArgs{}, nil)
	if err != nil {
		return err
	}

	projectId := ""
	if project.ProjectId != nil {
		projectId = *project.ProjectId
	} else if os.Getenv("GO_UNIT_TEST") == "" { // for testing we can just ignore this
		return errors.New("google project id not found")
	}

	registryUrl := pulumi.Sprintf("%s-docker.pkg.dev/%s/%s", r.region, projectId, r.repo.RepositoryId)
	registryHost := pulumi.Sprintf("%s-docker.pkg.dev", r.region)

	// get access token
	tokenCmd, err := local.NewCommand(ctx, "get-token", &local.CommandArgs{
		Create: pulumi.String("gcloud auth print-access-token"),
	})
	if err != nil {
		return err
	}

	imageName := r.fmtNameId(id, "image")

	// build and push the container image to artifact registry
	build := docker.DockerBuildArgs{
		Context: pulumi.String(cfg.Context),
	}
	if cfg.Dockerfile != nil {
		build.Dockerfile = pulumi.String(*cfg.Dockerfile)
	}
	img, err := docker.NewImage(ctx, imageName, &docker.ImageArgs{
		ImageName: pulumi.Sprintf("%s/%s:latest", registryUrl, imageName),
		Build:     build,
		Registry: &docker.RegistryArgs{
			Server:   registryHost,
			Username: pulumi.String("oauth2accesstoken"),
			Password: pulumi.ToSecret(tokenCmd.Stdout).(pulumi.StringOutput),
		},
	}, pulumi.DependsOn([]pulumi.Resource{r.repo}))
	if err != nil {
		return err
	}

	// create job definition
	job, err := cloudrunv2.NewJob(ctx, r.fmtNameId(id, "job"), &cloudrunv2.JobArgs{
		Location:           pulumi.String(r.region),
		Name:               pulumi.String(r.fmtNameId(id, "job")),
		DeletionProtection: pulumi.Bool(false),
		Template: &cloudrunv2.JobTemplateArgs{
			Template: cloudrunv2.JobTemplateTemplateArgs{
				Containers: cloudrunv2.JobTemplateTemplateContainerArray{
					&cloudrunv2.JobTemplateTemplateContainerArgs{
						Image: img.ImageName,
						Resources: &cloudrunv2.JobTemplateTemplateContainerResourcesArgs{
							Limits: pulumi.ToStringMap(map[string]string{
								"memory": fmt.Sprintf("%dMi", cfg.Memory),
								"cpu":    cfg.CPU,
							}),
						},
					},
				},
			},
		},
	}, pulumi.DependsOn([]pulumi.Resource{img}))
	if err != nil {
		return err
	}

	// create service account for job execution and grant necessary permissions
	execSa, err := serviceaccount.NewAccount(ctx, r.fmtNameId(id, "exec-sa"), &serviceaccount.AccountArgs{
		AccountId:   pulumi.String(fmt.Sprintf("%s-%s-exec-sa", r.stackName, id)),
		DisplayName: pulumi.String(r.fmtNameId(id, "exec-sa")),
	})
	if err != nil {
		return err
	}

	_, err = cloudrunv2.NewJobIamMember(ctx, r.fmtNameId(id, "invoker"), &cloudrunv2.JobIamMemberArgs{
		Project:  pulumi.String(projectId),
		Location: pulumi.String(r.region),
		Role:     pulumi.String("roles/run.invoker"),
		Name:     job.Name,
		Member:   pulumi.Sprintf("serviceAccount:%s", execSa.Email),
	})
	if err != nil {
		return err
	}

	_, err = projects.NewIAMMember(ctx, r.fmtNameId(id, "token-creator"), &projects.IAMMemberArgs{
		Project: pulumi.String(projectId),
		Role:    pulumi.String("roles/iam.serviceAccountTokenCreator"),
		Member:  pulumi.Sprintf("serviceAccount:service-%s@gcp-sa-eventarc.iam.gserviceaccount.com", project.Number),
	})
	if err != nil {
		return err
	}

	jobRunURI := pulumi.Sprintf(
		"https://%s-run.googleapis.com/apis/run.googleapis.com/v1/namespaces/%s/jobs/%s:run",
		r.region,
		project.Number,
		job.Name,
	)

	// create the eventarc resources to trigger the job on pubsub events
	bus, err := eventarc.NewMessageBus(ctx, r.fmtNameId(id, "bus"), &eventarc.MessageBusArgs{
		Project:      pulumi.String(projectId),
		Location:     pulumi.String(r.region),
		MessageBusId: pulumi.String(r.fmtNameId(id, "bus")),
	})
	if err != nil {
		return err
	}

	pipeline, err := eventarc.NewPipeline(ctx, r.fmtNameId(id, "pipeline"), &eventarc.PipelineArgs{
		Project:    pulumi.String(projectId),
		Location:   pulumi.String(r.region),
		PipelineId: pulumi.String(r.fmtNameId(id, "pipeline")),
		Destinations: eventarc.PipelineDestinationArray{
			&eventarc.PipelineDestinationArgs{
				HttpEndpoint: &eventarc.PipelineDestinationHttpEndpointArgs{
					Uri:                    jobRunURI,
					MessageBindingTemplate: pulumi.String(`{"body": ""}`),
				},
				AuthenticationConfig: &eventarc.PipelineDestinationAuthenticationConfigArgs{
					OauthToken: &eventarc.PipelineDestinationAuthenticationConfigOauthTokenArgs{
						ServiceAccount: execSa.Email,
						Scope:          pulumi.String("https://www.googleapis.com/auth/cloud-platform"),
					},
				},
			},
		},
		InputPayloadFormat: &eventarc.PipelineInputPayloadFormatArgs{
			Json: &eventarc.PipelineInputPayloadFormatJsonArgs{},
		},
	}, pulumi.DependsOn([]pulumi.Resource{bus, job}))
	if err != nil {
		return err
	}

	_, err = eventarc.NewEnrollment(ctx, r.fmtNameId(id, "enrollment"), &eventarc.EnrollmentArgs{
		Project:      pulumi.String(projectId),
		Location:     pulumi.String(r.region),
		EnrollmentId: pulumi.String(r.fmtNameId(id, "enrollment")),
		MessageBus:   bus.Name,
		Destination:  pipeline.Name,
		CelMatch:     pulumi.String("message.type == 'google.cloud.pubsub.topic.v1.messagePublished'"),
	}, pulumi.DependsOn([]pulumi.Resource{pipeline}))
	if err != nil {
		return err
	}

	// export what's required to trigger the job
	ctx.Export(r.fmtNameId(id, "bus-id"), bus.ID())
	ctx.Export(r.fmtNameId(id, "job"), job.ID())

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

func (r *GCPRegistry) initArtifcatRegistry(ctx *pulumi.Context) error {
	if r.repo != nil {
		return nil
	}

	repo, err := artifactregistry.NewRepository(ctx, r.fmtName("repo"), &artifactregistry.RepositoryArgs{
		Location:     pulumi.String(r.region),
		Format:       pulumi.String("DOCKER"),
		RepositoryId: pulumi.String(r.fmtName("repo")),
	})
	if err != nil {
		return err
	}

	r.repo = repo
	return nil
}

func (r *GCPRegistry) fmtNameId(id, name string) string {
	return fmt.Sprintf("%s-%s-%s-%s", r.projectName, r.stackName, id, name)
}

func (r *GCPRegistry) fmtName(name string) string {
	return fmt.Sprintf("%s-%s-%s", r.projectName, r.stackName, name)
}
