package runner

import (
	"context"
	"fmt"

	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../../../tests/fakes/runner.go . Runner
type Runner interface {
	Run(context.Context, map[string]any) (map[string]any, error)
}

//counterfeiter:generate -o ../../../../tests/fakes/containerrunner.go . ContainerRunner
type ContainerRunner interface {
	Start(context.Context) error
}

type RunnerFactory func(task *task.Task, projectName, stackName, region string) (Runner, error)

func NewRunner(task *task.Task, projectName, stackName, region string) (Runner, error) {
	switch task.Cloud {
	case schema.CloudProviderAWS:
		switch task.Type {
		case schema.TaskTypeFunction:
			return NewLambdaRunner(task, projectName, stackName, region)
		case schema.TaskTypeContainer:
			return NewFargateRunner(task, projectName, stackName, region)
		default:
			return nil, fmt.Errorf("unsupported task type %s for AWS", task.Type)
		}
	case schema.CloudProviderGCP:
		switch task.Type {
		case schema.TaskTypeFunction:
			return NewGCPFunctionRunner(task, projectName, stackName)
		case schema.TaskTypeContainer:
			return NewGCPJobRunner(task, projectName, stackName)
		default:
			return nil, fmt.Errorf("unsupported task type %s for GCP", task.Type)
		}
	default:
		return nil, fmt.Errorf("unsupported cloud provider %s", task.Cloud)
	}
}

func NewContainerRunner(task *task.Task, projectName, stackName, region string) (ContainerRunner, error) {
	switch task.Cloud {
	case schema.CloudProviderAWS:
		return NewFargateRunner(task, projectName, stackName, region)
	case schema.CloudProviderGCP:
		return NewGCPJobRunner(task, projectName, stackName)
	default:
		return nil, fmt.Errorf("unsupported cloud provider %s for container tasks", task.Cloud)
	}
}
