package runner

import (
	"context"
	"fmt"

	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/deploy"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../../../tests/fakes/runner.go . Runner
type Runner interface {
	Run(context.Context, map[string]any) (map[string]any, error)
}

type RunnerFactory func(task *deploy.TaskOutput, projectName, stackName string) (Runner, error)

func NewRunner(task *deploy.TaskOutput, projectName, stackName string) (Runner, error) {
	switch task.Cloud {
	case schema.CloudProviderAWS:
		switch task.Type {
		case schema.TaskTypeFunction:
			return NewLambdaRunner(task, projectName, stackName)
		case schema.TaskTypeContainer:
			return NewFargateRunner(task, projectName, stackName)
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
