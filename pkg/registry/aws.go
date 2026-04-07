package registry

import (
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/iam"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lambda"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type AwsRegistry struct {
	role *iam.Role
}

func newAwsRegistry(ctx *pulumi.Context) (*AwsRegistry, error) {
	// we need to initialise the role that will be used for the aws infra.
	// https://www.pulumi.com/registry/packages/aws/api-docs/iam/role/
	role, err := iam.NewRole(ctx, "lambda-exec-role", &iam.RoleArgs{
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
		Name: pulumi.String("lambda-exec-role"),
	})
	if err != nil {
		return nil, err
	}

	// need to apply the basic exec policy to the role.
	// https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html
	_, err = iam.NewRolePolicyAttachment(ctx, "lambda-basic-exec-policy", &iam.RolePolicyAttachmentArgs{
		Role:      role.Name,
		PolicyArn: pulumi.String("arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"),
	})
	if err != nil {
		return nil, err
	}

	return &AwsRegistry{role: role}, nil
}

func (r *AwsRegistry) DeployContainer(_ *pulumi.Context) error {
	return nil
}

func (r *AwsRegistry) DeployFunction(
	ctx *pulumi.Context,
	archive pulumi.ArchiveInput,
	id, runtime, handler string,
) error {
	// for go we need to use an OS only runtime.
	if runtime == "go" {
		runtime = "provided.al2023"
	}

	// deploy our function to aws
	function, err := lambda.NewFunction(ctx, id, &lambda.FunctionArgs{
		Runtime:    pulumi.String(runtime),
		Handler:    pulumi.String(handler),
		Code:       archive,
		Role:       r.role.Arn,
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

var _ Registry = &AwsRegistry{}
