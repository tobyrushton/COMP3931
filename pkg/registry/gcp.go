package registry

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/pulumi/pulumi-command/sdk/go/command/local"
	"github.com/pulumi/pulumi-docker/sdk/v4/go/docker"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/artifactregistry"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudfunctionsv2"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudrun"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudrunv2"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/organizations"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/projects"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/serviceaccount"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/storage"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/utils"
)

type GCPRegistry struct {
	projectName string
	stackName   string
	region      string

	functionBucket *storage.Bucket
	repo           *artifactregistry.Repository
	password       pulumi.StringOutput
}

func newGCPRegistry(_ *pulumi.Context, projectName, stackName, region string) (*GCPRegistry, error) {
	return &GCPRegistry{
		projectName: projectName,
		stackName:   stackName,
		region:      region,
	}, nil
}

func (r *GCPRegistry) DeployBucket(ctx *pulumi.Context, id string) (map[string]pulumi.Output, error) {
	bucket, err := r.deployBucket(ctx, r.fmtNameId(id, "bucket"))
	if err != nil {
		return nil, err
	}

	ctx.Export(r.fmtNameId(id, "bucket"), bucket.Name)

	return map[string]pulumi.Output{
		r.fmtNameId(id, "bucket"): bucket.Name,
	}, nil
}

func (r *GCPRegistry) DeployContainer(
	ctx *pulumi.Context,
	id string,
	cfg *schema.ContainerConfig,
	creds map[string]pulumi.StringOutput,
) (map[string]pulumi.Output, error) {
	if err := r.initArtifcatRegistry(ctx); err != nil {
		return nil, err
	}

	project, err := organizations.LookupProject(ctx, &organizations.LookupProjectArgs{}, nil)
	if err != nil {
		return nil, err
	}

	projectId := ""
	if project.ProjectId != nil {
		projectId = *project.ProjectId
	} else if os.Getenv("GO_UNIT_TEST") == "" { // for testing we can just ignore this
		return nil, errors.New("google project id not found")
	}

	var dockerImage pulumi.StringOutput
	if cfg.DockerImage == nil {
		registryUrl := pulumi.Sprintf("%s-docker.pkg.dev/%s/%s", r.region, projectId, r.repo.RepositoryId)
		registryHost := pulumi.Sprintf("%s-docker.pkg.dev", r.region)

		imageName := r.fmtNameId(id, "image")

		// build and push the container image to artifact registry
		build := docker.DockerBuildArgs{
			Context:  pulumi.String(cfg.Context),
			Platform: pulumi.String("linux/amd64"),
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
				Password: pulumi.ToSecret(r.password).(pulumi.StringOutput),
			},
		}, pulumi.DependsOn([]pulumi.Resource{r.repo}))
		if err != nil {
			return nil, err
		}

		dockerImage = img.ImageName
	} else {
		dockerImage = pulumi.String(*cfg.DockerImage).ToStringOutput()
	}

	jobContainer := &cloudrunv2.JobTemplateTemplateContainerArgs{
		Image: dockerImage,
		Resources: &cloudrunv2.JobTemplateTemplateContainerResourcesArgs{
			Limits: pulumi.ToStringMap(map[string]string{
				"memory": fmt.Sprintf("%dMi", cfg.Memory),
				"cpu":    cfg.CPU,
			}),
		},
	}

	if creds != nil {
		envArray := cloudrunv2.JobTemplateTemplateContainerEnvArray{}
		for k, v := range creds {
			envArray = append(envArray, &cloudrunv2.JobTemplateTemplateContainerEnvArgs{
				Name:  pulumi.String(k),
				Value: v,
			})
		}
		jobContainer.Envs = envArray
	}

	// create job definition
	job, err := cloudrunv2.NewJob(ctx, r.fmtNameId(id, "job"), &cloudrunv2.JobArgs{
		Location:           pulumi.String(r.region),
		Name:               pulumi.String(r.fmtNameId(id, "job")),
		DeletionProtection: pulumi.Bool(false),
		Template: &cloudrunv2.JobTemplateArgs{
			Template: cloudrunv2.JobTemplateTemplateArgs{
				Timeout: pulumi.String("86400s"),
				Containers: cloudrunv2.JobTemplateTemplateContainerArray{
					jobContainer,
				},
			},
		},
	})
	if err != nil {
		return nil, err
	}

	// export what's required to trigger the job
	ctx.Export(r.fmtNameId(id, "job"), job.ID())

	return map[string]pulumi.Output{
		r.fmtNameId(id, "job"): job.ID(),
	}, nil
}

func (r *GCPRegistry) DeployFunction(
	ctx *pulumi.Context,
	archive pulumi.Archive,
	id string,
	cfg *schema.FunctionConfig,
	creds map[string]pulumi.StringOutput,
) (map[string]pulumi.Output, error) {
	if err := r.initFunctionBucket(ctx); err != nil {
		return nil, err
	}

	// save source code to bucket
	bucketObject, err := storage.NewBucketObject(ctx, r.fmtNameId(id, "zip"), &storage.BucketObjectArgs{
		Bucket: r.functionBucket.Name,
		Source: archive,
		Name:   pulumi.String(fmt.Sprintf("%s.zip", id)),
	})
	if err != nil {
		return nil, err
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
			AvailableMemory:      pulumi.String(fmt.Sprintf("%dMi", cfg.Memory)),
			TimeoutSeconds:       pulumi.Int(cfg.Timeout),
			IngressSettings:      pulumi.String("ALLOW_ALL"),
			EnvironmentVariables: credsToStringMapInput(creds, false),
		},
	})
	if err != nil {
		return nil, err
	}

	// create invoker for function
	_, err = cloudfunctionsv2.NewFunctionIamMember(ctx, r.fmtNameId(id, "invoker"), &cloudfunctionsv2.FunctionIamMemberArgs{
		Project:       function.Project,
		CloudFunction: function.Name,
		Location:      function.Location,
		Role:          pulumi.String("roles/cloudfunctions.invoker"),
		Member:        pulumi.String("allUsers"),
	})

	if err != nil {
		return nil, err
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
		return nil, err
	}

	ctx.Export(r.fmtNameId(id, "url"), function.Url)

	return map[string]pulumi.Output{
		r.fmtNameId(id, "url"): function.Url,
	}, nil
}

func (r *GCPRegistry) GetCredentials(ctx *pulumi.Context) (map[string]pulumi.StringOutput, error) {
	sa, err := serviceaccount.NewAccount(ctx, r.fmtName("sa"), &serviceaccount.AccountArgs{
		AccountId:   pulumi.String(utils.TruncateString(r.fmtName("sa"), 30)), // account id has a max length of 30 chars
		DisplayName: pulumi.String(r.fmtName("sa")),
	})
	if err != nil {
		return nil, err
	}

	roles := []string{
		"roles/storage.objectAdmin",           // allows bucket access
		"roles/run.invoker",                   // allows invoking cloud run jobs
		"roles/run.jobsExecutorWithOverrides", // allows setting env vars and other overrides
		"roles/run.viewer",
		"roles/iam.serviceAccountUser",
	}

	for _, role := range roles {
		_, err := projects.NewIAMMember(ctx, r.fmtName(role), &projects.IAMMemberArgs{
			Project: sa.Project,
			Role:    pulumi.String(role),
			Member:  pulumi.Sprintf("serviceAccount:%s", sa.Email),
		})
		if err != nil {
			return nil, err
		}
	}

	key, err := serviceaccount.NewKey(ctx, r.fmtName("sa-key"), &serviceaccount.KeyArgs{
		ServiceAccountId: sa.Name,
	})
	if err != nil {
		return nil, err
	}

	return map[string]pulumi.StringOutput{
		"GOOGLE_CREDENTIALS": key.PrivateKey,
	}, nil
}

func (r *GCPRegistry) deployBucket(ctx *pulumi.Context, name string) (*storage.Bucket, error) {
	return storage.NewBucket(
		ctx,
		name,
		&storage.BucketArgs{
			Location:                 pulumi.String(r.region),
			UniformBucketLevelAccess: pulumi.Bool(true),
			ForceDestroy:             pulumi.Bool(true),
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

	// get access token
	tokenCmd, err := local.NewCommand(ctx, "get-token", &local.CommandArgs{
		Create: pulumi.String("gcloud auth print-access-token"),
	})
	if err != nil {
		return err
	}

	r.repo = repo
	r.password = tokenCmd.Stdout

	return nil
}

func (r *GCPRegistry) fmtNameId(id, name string) string {
	return fmt.Sprintf("%s-%s-%s-%s", r.projectName, r.stackName, id, name)
}

func (r *GCPRegistry) fmtName(name string) string {
	return fmt.Sprintf("%s-%s-%s", r.projectName, r.stackName, name)
}

// convert map[string]pulumi.StringOutput to pulumi.StringMapInput
func credsToStringMapInput(creds map[string]pulumi.StringOutput, lambda bool) pulumi.StringMapInput {
	keys := make([]string, 0, len(creds))
	vals := make([]any, 0, len(creds))
	for k, v := range creds {
		if lambda && strings.HasPrefix(k, "AWS") {
			continue
		}
		keys = append(keys, k)
		vals = append(vals, v)
	}

	return pulumi.All(vals...).ApplyT(func(resolved []any) map[string]string {
		env := map[string]string{}
		for i, val := range resolved {
			var value string
			switch v := val.(type) {
			case string:
				value = v
			case pulumi.ID:
				value = string(v)
			}

			env[keys[i]] = value
		}
		return env
	}).(pulumi.StringMapOutput)
}
