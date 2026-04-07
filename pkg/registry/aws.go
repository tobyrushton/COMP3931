package registry

import (
	"fmt"

	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ec2"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ecr"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ecs"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/iam"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lambda"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lb"
	elb "github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lb"
	awsx "github.com/pulumi/pulumi-awsx/sdk/v2/go/awsx/ec2"
	"github.com/pulumi/pulumi-docker/sdk/v4/go/docker"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type repoCreds struct {
	Username string
	Password string
}

type cluster struct {
	vpc *awsx.Vpc
	sg  *ec2.SecurityGroup

	cluster  *ecs.Cluster
	lb       *elb.LoadBalancer
	listener *elb.Listener

	repo     *ecr.Repository
	repoUser pulumi.StringOutput
	repoPass pulumi.StringOutput
}

type AwsRegistry struct {
	projectName string
	stackName   string

	cluster *cluster
}

func newAwsRegistry(ctx *pulumi.Context, projectName, stackName string) (*AwsRegistry, error) {
	return &AwsRegistry{
		projectName: projectName,
		stackName:   stackName,
	}, nil
}

func (r *AwsRegistry) DeployContainer(ctx *pulumi.Context, path string, id string) error {
	if err := r.initCluster(ctx); err != nil {
		return err
	}

	role, err := r.createFargateRole(ctx, id)
	if err != nil {
		return err
	}

	tg, err := elb.NewTargetGroup(ctx, r.fmtNameId(id, "tg"), &elb.TargetGroupArgs{
		Port:       pulumi.Int(80),
		Protocol:   pulumi.String("HTTP"),
		TargetType: pulumi.String("ip"),
		VpcId:      r.cluster.vpc.VpcId,
	})
	if err != nil {
		return err
	}

	_, err = lb.NewListenerRule(ctx, r.fmtNameId(id, "rule"), &lb.ListenerRuleArgs{
		ListenerArn: r.cluster.listener.Arn,
		Actions: lb.ListenerRuleActionArray{
			&lb.ListenerRuleActionArgs{
				Type:           pulumi.String("forward"),
				TargetGroupArn: tg.Arn,
			},
		},
		Conditions: lb.ListenerRuleConditionArray{
			&lb.ListenerRuleConditionArgs{
				PathPattern: &lb.ListenerRuleConditionPathPatternArgs{
					Values: pulumi.StringArray{pulumi.String(id + "*")},
				},
			},
		},
	})
	if err != nil {
		return err
	}

	// Build the container image (requires local Docker daemon)
	image, err := docker.NewImage(ctx, r.fmtNameId(id, "image"), &docker.ImageArgs{
		Build: docker.DockerBuildArgs{
			Context:  pulumi.String(path),
			Platform: pulumi.String("linux/amd64"),
		},
		ImageName: r.cluster.repo.RepositoryUrl,
		Registry: docker.RegistryArgs{
			Server:   r.cluster.repo.RepositoryUrl,
			Username: r.cluster.repoUser,
			Password: r.cluster.repoPass,
		},
	})
	if err != nil {
		return err
	}

	// Create the container definition
	containerDef := image.ImageName.ApplyT(func(name string) (string, error) {
		fmtstr := `[{
				"name": "my-app",
				"image": %q,
				"portMappings": [{
					"containerPort": 80,
					"hostPort": 80,
					"protocol": "tcp"
				}]
			}]`
		return fmt.Sprintf(fmtstr, name), nil
	}).(pulumi.StringOutput)

	// Spin up a load balanced service running the container image created earlier
	appTask, err := ecs.NewTaskDefinition(ctx, r.fmtNameId(id, "task"), &ecs.TaskDefinitionArgs{
		Family:                  pulumi.String("fargate-task-definition"),
		Cpu:                     pulumi.String("256"),
		Memory:                  pulumi.String("512"),
		NetworkMode:             pulumi.String("awsvpc"),
		RequiresCompatibilities: pulumi.StringArray{pulumi.String("FARGATE")},
		ExecutionRoleArn:        role.Arn,
		ContainerDefinitions:    containerDef,
	})
	if err != nil {
		return err
	}

	_, err = ecs.NewService(ctx, r.fmtNameId(id, "svc"), &ecs.ServiceArgs{
		Cluster:        r.cluster.cluster.Arn,
		DesiredCount:   pulumi.Int(5),
		LaunchType:     pulumi.String("FARGATE"),
		TaskDefinition: appTask.Arn,
		NetworkConfiguration: &ecs.ServiceNetworkConfigurationArgs{
			AssignPublicIp: pulumi.Bool(true),
			Subnets:        r.cluster.vpc.PublicSubnetIds,
			SecurityGroups: pulumi.StringArray{r.cluster.sg.ID().ToStringOutput()},
		},
		LoadBalancers: ecs.ServiceLoadBalancerArray{
			ecs.ServiceLoadBalancerArgs{
				TargetGroupArn: tg.Arn,
				ContainerName:  pulumi.String("my-app"),
				ContainerPort:  pulumi.Int(80),
			},
		},
	}, pulumi.DependsOn([]pulumi.Resource{r.cluster.listener}))
	if err != nil {
		return err
	}

	// export web address for the service.
	ctx.Export(id, r.cluster.lb.DnsName)

	return nil
}

func (r *AwsRegistry) DeployFunction(
	ctx *pulumi.Context,
	archive pulumi.ArchiveInput,
	id, runtime, handler string,
) error {
	role, err := r.createLambdaRole(ctx, id)
	if err != nil {
		return err
	}
	// for go we need to use an OS only runtime.
	if runtime == "go" {
		runtime = "provided.al2023"
	}

	// deploy our function to aws
	function, err := lambda.NewFunction(ctx, id, &lambda.FunctionArgs{
		Runtime:    pulumi.String(runtime),
		Handler:    pulumi.String(handler),
		Code:       archive,
		Role:       role.Arn,
		Timeout:    pulumi.Int(10),  // temp max timeout
		MemorySize: pulumi.Int(128), // temp memory size
		Name:       pulumi.String(id),
	})
	if err != nil {
		return err
	}

	ctx.Export(id, function.Arn)

	return nil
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
	})
	if err != nil {
		return nil, err
	}

	// need to apply the basic exec policy to the role.
	// https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html
	_, err = iam.NewRolePolicyAttachment(ctx, r.fmtNameId(id, "exec-policy"), &iam.RolePolicyAttachmentArgs{
		Role:      role.Name,
		PolicyArn: pulumi.String("arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"),
	})
	if err != nil {
		return nil, err
	}

	return role, nil
}

func (r *AwsRegistry) createFargateRole(ctx *pulumi.Context, id string) (*iam.Role, error) {
	// We need to create a role that allows for the task to be executed.
	role, err := iam.NewRole(ctx, r.fmtNameId(id, "role"), &iam.RoleArgs{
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
		Name: pulumi.String(r.fmtNameId(id, "role")),
	})
	if err != nil {
		return nil, err
	}

	// attach the execution policy to the role.
	_, err = iam.NewRolePolicyAttachment(ctx, r.fmtNameId(id, "policy"), &iam.RolePolicyAttachmentArgs{
		Role:      role.Name,
		PolicyArn: pulumi.String("arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"),
	})
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (r *AwsRegistry) initCluster(ctx *pulumi.Context) error {
	if r.cluster != nil {
		return nil
	}

	// first we need to creat the vpc that the ecs cluster will run in.
	vpcCidrBlock := "10.0.0.0/16"
	vpc, err := awsx.NewVpc(ctx, r.fmtName("vpc"), &awsx.VpcArgs{
		CidrBlock:          &vpcCidrBlock,
		EnableDnsHostnames: pulumi.Bool(true),
	})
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
				Protocol:   pulumi.String("tcp"),
				FromPort:   pulumi.Int(80),
				ToPort:     pulumi.Int(80),
				CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			},
		},
	})
	if err != nil {
		return err
	}

	// create the cluster that will run our services
	c, err := ecs.NewCluster(ctx, r.fmtName("cluster"), nil)
	if err != nil {
		return err
	}

	// create a load balancer to listen for HTTP traffic on port 80.
	lb, err := elb.NewLoadBalancer(ctx, r.fmtName("lb"), &elb.LoadBalancerArgs{
		Subnets:        vpc.PublicSubnetIds,
		SecurityGroups: pulumi.StringArray{sg.ID().ToStringOutput()},
	})
	if err != nil {
		return err
	}

	// create our listener on port 80
	listener, err := elb.NewListener(ctx, r.fmtName("listener"), &elb.ListenerArgs{
		LoadBalancerArn: lb.Arn,
		Port:            pulumi.Int(80),
		DefaultActions: elb.ListenerDefaultActionArray{
			elb.ListenerDefaultActionArgs{
				Type: pulumi.String("fixed-response"),
				FixedResponse: elb.ListenerDefaultActionFixedResponseArgs{
					ContentType: pulumi.String("text/plain"),
					MessageBody: pulumi.String("Not found"),
					StatusCode:  pulumi.String("404"),
				},
			},
		},
	})
	if err != nil {
		return err
	}

	// create ecr repo to store our container images
	repo, err := ecr.NewRepository(ctx, r.fmtName("repo"), &ecr.RepositoryArgs{
		ForceDelete: pulumi.Bool(true),
	})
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

	r.cluster = &cluster{
		vpc:      vpc,
		sg:       sg,
		cluster:  c,
		lb:       lb,
		listener: listener,
		repo:     repo,
		repoUser: repoUser,
		repoPass: repoPass,
	}

	return nil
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

var _ Registry = &AwsRegistry{}
