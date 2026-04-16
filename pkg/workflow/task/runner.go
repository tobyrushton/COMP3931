package task

import "context"

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../../tests/fakes/runner.go . Runner
type Runner interface {
	Run(context.Context) (map[string]any, error)
}

type RunnerFactory func(task *TaskOutput, projectName, stackName string) (Runner, error)

func NewRunner(task *TaskOutput, projectName, stackName string) (Runner, error) {
	return nil, nil
}
