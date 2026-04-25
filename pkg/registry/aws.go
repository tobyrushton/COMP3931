package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/cloudwatch"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ec2"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ecr"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ecs"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/iam"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lambda"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
	awsx "github.com/pulumi/pulumi-awsx/sdk/v2/go/awsx/ec2"
	"github.com/pulumi/pulumi-docker/sdk/v4/go/docker"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type repoCreds struct {
	Username string
	Password string
}

type cluster struct {
	vpc *awsx.Vpc
	sg  *ec2.SecurityGroup

	cluster *ecs.Cluster

	repo     *ecr.Repository
	repoUser pulumi.StringOutput
	repoPass pulumi.StringOutput

	logGroup *cloudwatch.LogGroup
}

type AwsRegistry struct {
	projectName string
	stackName   string
	region      string

	provider *aws.Provider

	cluster *cluster
}

func newAwsRegistry(ctx *pulumi.Context, projectName, stackName, region string) (*AwsRegistry, error) {
	provider, err := aws.NewProvider(ctx, "aws-provider", &aws.ProviderArgs{
		Region: pulumi.String(region),
	})
	if err != nil {
		return nil, err
	}

	return &AwsRegistry{
		projectName: projectName,
		stackName:   stackName,
		provider:    provider,
		region:      region,
	}, nil
}

func (r *AwsRegistry) DeployBucket(ctx *pulumi.Context, id string) (map[string]pulumi.Output, error) {
	name := r.fmtNameId(id, "bucket")

	bucket, err := s3.NewBucket(ctx, name, &s3.BucketArgs{
		Bucket:       pulumi.String(name),
		ForceDestroy: pulumi.Bool(true),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	ctx.Export(name, bucket.ID())

	return map[string]pulumi.Output{
		name: bucket.ID(),
	}, nil
}

func (r *AwsRegistry) DeployContainer(
	ctx *pulumi.Context,
	id string,
	cfg *schema.ContainerConfig,
	creds map[string]pulumi.StringOutput,
) (map[string]pulumi.Output, error) {
	if err := checkContainerExists(cfg.Context, cfg.Dockerfile); err != nil {
		return nil, fmt.Errorf("container context or dockerfile does not exist: %w", err)
	}

	if err := r.initCluster(ctx); err != nil {
		return nil, err
	}

	execRole, taskRole, err := r.createFargateRoles(ctx, id)
	if err != nil {
		return nil, err
	}

	var dockerImage pulumi.StringOutput
	if cfg.DockerImage == nil {
		// build and push the container image to ecr
		build := docker.DockerBuildArgs{
			Context:  pulumi.String(cfg.Context),
			Platform: pulumi.String("linux/amd64"),
		}
		if cfg.Dockerfile != nil {
			build.Dockerfile = pulumi.String(*cfg.Dockerfile)
		}

		imageName := r.cluster.repo.RepositoryUrl.ApplyT(func(url string) string {
			return fmt.Sprintf("%s:%s", url, id)
		}).(pulumi.StringOutput)

		image, err := docker.NewImage(ctx, r.fmtNameId(id, "image"), &docker.ImageArgs{
			Build:     build,
			ImageName: imageName,
			Registry: docker.RegistryArgs{
				Server:   r.cluster.repo.RepositoryUrl,
				Username: r.cluster.repoUser,
				Password: r.cluster.repoPass,
			},
		})
		if err != nil {
			return nil, err
		}

		dockerImage = image.ImageName
	} else {
		dockerImage = pulumi.String(*cfg.DockerImage).ToStringOutput()
	}

	envJson := marshalContainerEnvVars(creds)

	// create the container definition for the task
	containerDef := pulumi.All(dockerImage, envJson, r.cluster.logGroup.Name).ApplyT(func(args []interface{}) (string, error) {
		name := args[0].(string)
		env := args[1].(string)
		logGroup := args[2].(string)

		fmtstr := `[{
				"name": "my-app",
				"image": %q,
				"environment": %s,
				"logConfiguration": {
					"logDriver": "awslogs",
					"options": {
						"awslogs-group": %q,
						"awslogs-region": "%s",
						"awslogs-stream-prefix": "ecs"
					}
				}
			}]`
		return fmt.Sprintf(fmtstr, name, env, logGroup, r.region), nil
	}).(pulumi.StringOutput)

	// create the task definition for the service, this will define how the container should be run.
	taskDef, err := ecs.NewTaskDefinition(ctx, r.fmtNameId(id, "task"), &ecs.TaskDefinitionArgs{
		Family:                  pulumi.String(r.fmtNameId(id, "definition")),
		Cpu:                     pulumi.String(cfg.CPU),
		Memory:                  pulumi.String(strconv.Itoa(cfg.Memory)),
		NetworkMode:             pulumi.String("awsvpc"),
		RequiresCompatibilities: pulumi.StringArray{pulumi.String("FARGATE")},
		ExecutionRoleArn:        execRole.Arn,
		TaskRoleArn:             taskRole.Arn,
		ContainerDefinitions:    containerDef,
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	// export what is required to run the container
	ctx.Export(r.fmtNameId(id, "task-arn"), taskDef.Arn)
	ctx.Export(r.fmtNameId(id, "cluster-arn"), r.cluster.cluster.Arn)
	ctx.Export(r.fmtNameId(id, "subnets"), r.cluster.vpc.PublicSubnetIds)
	ctx.Export(r.fmtNameId(id, "sg"), r.cluster.sg.ID())

	return map[string]pulumi.Output{
		r.fmtNameId(id, "task-arn"):    taskDef.Arn,
		r.fmtNameId(id, "cluster-arn"): r.cluster.cluster.Arn,
		r.fmtNameId(id, "subnets"):     r.cluster.vpc.PublicSubnetIds,
		r.fmtNameId(id, "sg"):          r.cluster.sg.ID(),
	}, nil
}

func (r *AwsRegistry) DeployFunction(
	ctx *pulumi.Context,
	archive pulumi.Archive,
	id string,
	cfg *schema.FunctionConfig,
	creds map[string]pulumi.StringOutput,
) (map[string]pulumi.Output, error) {
	role, err := r.createLambdaRole(ctx, id)
	if err != nil {
		return nil, err
	}

	runtime := cfg.Runtime
	// for go we need to use an OS only runtime.
	if runtime == "go" {
		runtime = "provided.al2023"
	}

	_, handler := cfg.GetPathAndHandler()

	var envVars lambda.FunctionEnvironmentArgs
	if creds != nil {
		envVars.Variables = credsToStringMapInput(creds, true)
	}

	// deploy our function to aws
	function, err := lambda.NewFunction(ctx, r.fmtName(id), &lambda.FunctionArgs{
		Runtime:     pulumi.String(runtime),
		Handler:     pulumi.String(handler),
		Code:        archive,
		Role:        role.Arn,
		Timeout:     pulumi.Int(cfg.Timeout),
		MemorySize:  pulumi.Int(cfg.Memory),
		Name:        pulumi.String(r.fmtName(id)),
		Environment: envVars,
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	ctx.Export(r.fmtName(id), function.Arn)

	return map[string]pulumi.Output{
		r.fmtName(id): function.Arn,
	}, nil
}

func (r *AwsRegistry) GetCredentials(ctx *pulumi.Context) (map[string]pulumi.StringOutput, error) {
	user, err := iam.NewUser(ctx, r.fmtName("user"), &iam.UserArgs{
		Name: pulumi.String(r.fmtName("user")),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	// add new policy that allows for s3 access, lambda invocation and ecs task execution.
	_, err = iam.NewUserPolicy(ctx, r.fmtName("user-policy"), &iam.UserPolicyArgs{
		User: user.Name,
		Policy: pulumi.String(`{
   			"Version": "2012-10-17",
    		"Statement": [
        		{
            		"Effect": "Allow",
            		"Action": [
                		"s3:GetObject",
                		"s3:PutObject",
                		"s3:DeleteObject",
                		"s3:ListBucket"
            		],
            		"Resource": ["arn:aws:s3:::*", "arn:aws:s3:::*/*"]
        		},
        		{
            		"Effect": "Allow",
            		"Action": [
                		"lambda:InvokeFunction"
            		],
            		"Resource": "arn:aws:lambda:*:*:function:*"
        		},
        		{
          			"Effect": "Allow",
            		"Action": [
                		"ecs:RunTask",
                		"ecs:DescribeTasks",
                		"ecs:StopTask"
            		],
            		"Resource": "*"
        		},
        		{
            		"Effect": "Allow",
            		"Action": [
                		"iam:PassRole"
            		],
            		"Resource": "*"
        		}
    		]
		}`),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	accessKey, err := iam.NewAccessKey(ctx, r.fmtName("sa-key"), &iam.AccessKeyArgs{
		User: user.Name,
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	return map[string]pulumi.StringOutput{
		"AWS_ACCESS_KEY_ID":     pulumi.StringOutput(accessKey.ID()),
		"AWS_SECRET_ACCESS_KEY": accessKey.Secret,
		"AWS_REGION":            pulumi.String(r.region).ToStringOutput(),
	}, nil
}

func (r *AwsRegistry) createLambdaRole(ctx *pulumi.Context, id string) (*iam.Role, error) {
	// we need to initialise the role that will be used to execute the lambda function.
	// https://www.pulumi.com/registry/packages/aws/api-docs/iam/role/
	role, err := iam.NewRole(ctx, r.fmtNameId(id, "exec-role"), &iam.RoleArgs{
		AssumeRolePolicy: pulumi.String(`{
		  "Version": "2012-10-17",
                "Statement": [{
                    "Action": "sts:AssumeRole",
                    "Effect": "Allow",
                    "Principal": {
                        "Service": "lambda.amazonaws.com"
                    }
                }]
		}`),
		Name: pulumi.String(r.fmtNameId(id, "exec-role")),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	// need to apply the basic exec policy to the role.
	// https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html
	_, err = iam.NewRolePolicyAttachment(ctx, r.fmtNameId(id, "exec-policy"), &iam.RolePolicyAttachmentArgs{
		Role:      role.Name,
		PolicyArn: pulumi.String("arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	// s3 access
	_, err = iam.NewRolePolicy(ctx, r.fmtNameId(id, "s3-policy"), &iam.RolePolicyArgs{
		Role: role.Name,
		Policy: pulumi.String(`{
            "Version": "2012-10-17",
            "Statement": [{
                "Effect": "Allow",
                "Action": [
                    "s3:GetObject",
                    "s3:PutObject",
                    "s3:DeleteObject",
                    "s3:ListBucket"
                ],
                "Resource": ["arn:aws:s3:::*", "arn:aws:s3:::*/*"]
            }]
        }`),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, err
	}

	return role, nil
}

func (r *AwsRegistry) createFargateRoles(ctx *pulumi.Context, id string) (*iam.Role, *iam.Role, error) {
	// We need to create a role that allows for the task to be executed.
	execRole, err := iam.NewRole(ctx, r.fmtNameId(id, "exec-role"), &iam.RoleArgs{
		AssumeRolePolicy: pulumi.String(`{
   			"Version": "2008-10-17",
    		"Statement": [{
        		"Sid": "",
        		"Effect": "Allow",
        		"Principal": {
            		"Service": "ecs-tasks.amazonaws.com"
        		},
        	"Action": "sts:AssumeRole"
    		}]
		}`),
		Name: pulumi.String(r.fmtNameId(id, "exec-role")),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, nil, err
	}

	// attach the execution policy to the role.
	_, err = iam.NewRolePolicyAttachment(ctx, r.fmtNameId(id, "exec-policy"), &iam.RolePolicyAttachmentArgs{
		Role:      execRole.Name,
		PolicyArn: pulumi.String("arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, nil, err
	}

	// allow for exec role to access logs
	_, err = iam.NewRolePolicyAttachment(ctx, r.fmtNameId(id, "exec-logs-policy"), &iam.RolePolicyAttachmentArgs{
		Role:      execRole.Name,
		PolicyArn: pulumi.String("arn:aws:iam::aws:policy/CloudWatchLogsFullAccess"),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, nil, err
	}

	// create the role that will be assumed by the task. This is important for accessing s3 resources.
	taskRole, err := iam.NewRole(ctx, r.fmtNameId(id, "task-role"), &iam.RoleArgs{
		AssumeRolePolicy: pulumi.String(`{
            "Version": "2012-10-17",
            "Statement": [{
                "Effect": "Allow",
                "Principal": { 
					"Service": [
						"ecs-tasks.amazonaws.com",
						"ecs.amazonaws.com"
					]
				},
                "Action": "sts:AssumeRole"
            }]
        }`),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, nil, err
	}

	// attach policy to allow access to s3
	_, err = iam.NewRolePolicy(ctx, r.fmtNameId(id, "task-role-s3-policy"), &iam.RolePolicyArgs{
		Role: taskRole.Name,
		Policy: pulumi.String(`{
            "Version": "2012-10-17",
            "Statement": [{
                "Effect": "Allow",
                "Action": [
                    "s3:GetObject",
                    "s3:PutObject",
                    "s3:DeleteObject",
                    "s3:ListBucket"
                ],
                "Resource": [
					"arn:aws:s3:::*",
					"arn:aws:s3:::*/*"
                ]
            }]
        }`),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return nil, nil, err
	}

	return execRole, taskRole, nil
}

func (r *AwsRegistry) initCluster(ctx *pulumi.Context) error {
	if r.cluster != nil {
		return nil
	}

	// first we need to creat the vpc that the ecs cluster will run in.
	vpcCidrBlock := "10.0.0.0/16"
	strategy := awsx.SubnetAllocationStrategyAuto
	vpc, err := awsx.NewVpc(ctx, r.fmtName("vpc"), &awsx.VpcArgs{
		CidrBlock:          &vpcCidrBlock,
		EnableDnsHostnames: pulumi.Bool(true),
		SubnetStrategy:     &strategy,
		NatGateways: &awsx.NatGatewayConfigurationArgs{
			Strategy: awsx.NatGatewayStrategyNone,
		},
		SubnetSpecs: []awsx.SubnetSpecArgs{
			{
				Type: awsx.SubnetTypePublic,
			},
		},
	}, pulumi.Provider(r.provider))
	if err != nil {
		return err
	}

	// we need to create a security group for the cluster to use.
	sg, err := ec2.NewSecurityGroup(ctx, r.fmtName("sg"), &ec2.SecurityGroupArgs{
		VpcId: vpc.VpcId,
		Egress: ec2.SecurityGroupEgressArray{
			ec2.SecurityGroupEgressArgs{
				Protocol:   pulumi.String("-1"),
				FromPort:   pulumi.Int(0),
				ToPort:     pulumi.Int(0),
				CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			},
		},
		Ingress: ec2.SecurityGroupIngressArray{
			ec2.SecurityGroupIngressArgs{
				Protocol:   pulumi.String("-1"),
				FromPort:   pulumi.Int(0),
				ToPort:     pulumi.Int(0),
				CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			},
		},
		Name: pulumi.String(r.fmtName("sg")),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return err
	}

	// create the cluster that will run our services
	c, err := ecs.NewCluster(ctx, r.fmtName("cluster"), &ecs.ClusterArgs{
		Name: pulumi.String(r.fmtName("cluster")),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return err
	}

	// create ecr repo to store our container images
	repo, err := ecr.NewRepository(ctx, r.fmtName("repo"), &ecr.RepositoryArgs{
		ForceDelete: pulumi.Bool(true),
		Name:        pulumi.String(r.fmtName("repo")),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return err
	}

	rc := getRepoCreds(ctx, repo.RegistryId)
	repoUser := rc.ApplyT(func(c interface{}) string {
		return c.(repoCreds).Username
	}).(pulumi.StringOutput)
	repoPass := rc.ApplyT(func(c interface{}) string {
		return c.(repoCreds).Password
	}).(pulumi.StringOutput)

	logGroup, err := cloudwatch.NewLogGroup(ctx, r.fmtName("log-group"), &cloudwatch.LogGroupArgs{
		Name:            pulumi.String(r.fmtName("logs")),
		RetentionInDays: pulumi.Int(7),
	}, pulumi.Provider(r.provider))
	if err != nil {
		return err
	}

	r.cluster = &cluster{
		vpc:      vpc,
		sg:       sg,
		cluster:  c,
		repo:     repo,
		repoUser: repoUser,
		repoPass: repoPass,
		logGroup: logGroup,
	}

	return nil
}

func checkContainerExists(context string, dockerfile *string) error {
	_, err := os.Stat(context)
	if err != nil {
		return err
	}

	if dockerfile != nil {
		_, err = os.Stat(*dockerfile)
		if err != nil {
			return err
		}
	}
	return err
}

func (r *AwsRegistry) fmtNameId(id, name string) string {
	return fmt.Sprintf("%s-%s-%s-%s", r.projectName, r.stackName, id, name)
}

func (r *AwsRegistry) fmtName(name string) string {
	return fmt.Sprintf("%s-%s-%s", r.projectName, r.stackName, name)
}

// helper to get registry credentials for pushing container images to ecr.
// taken from https://github.com/pulumi/examples/blob/master/aws-go-fargate/main.go
func getRepoCreds(ctx *pulumi.Context, rid pulumi.StringInput) pulumi.Output {
	return rid.ToStringOutput().ApplyT(func(rid string) (repoCreds, error) {
		creds, err := ecr.GetAuthorizationToken(ctx, &ecr.GetAuthorizationTokenArgs{
			RegistryId: &rid,
		})
		if err != nil {
			return repoCreds{}, err
		}
		return repoCreds{
			Username: creds.UserName,
			Password: creds.Password,
		}, nil
	})
}

// helper function that marshals env vars into a json string array
func marshalContainerEnvVars(creds map[string]pulumi.StringOutput) pulumi.StringOutput {
	var envVars []interface{}
	for k, v := range creds {
		envVars = append(envVars, pulumi.String(k), v)
	}

	return pulumi.All(envVars...).ApplyT(func(args []interface{}) (string, error) {
		envMap := make([]map[string]string, 0)

		for i := 0; i < len(args); i += 2 {
			key := args[i].(string)

			var value string
			switch v := args[i+1].(type) {
			case string:
				value = v
			case pulumi.ID:
				value = string(v)
			default:
				return "", fmt.Errorf("unexpected env var type %T", v)
			}

			envMap = append(envMap, map[string]string{
				"name":  key,
				"value": value,
			})
		}

		envBytes, err := json.Marshal(envMap)
		if err != nil {
			return "", err
		}

		return string(envBytes), nil
	}).(pulumi.StringOutput)
}

var _ Registry = &AwsRegistry{}
