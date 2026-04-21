package app

import (
	"context"
	"errors"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/paths"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/deploy"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

type App struct {
	wf        schema.Workflow
	paths     paths.IPaths
	registrar registry.RegistryFactory
	bundler   bundler.Bundler
	stack     stack.IStack
}

func NewApp(
	wf schema.Workflow,
	paths paths.IPaths,
	registrar registry.RegistryFactory,
	bundler bundler.Bundler,
	stack stack.IStack,
) (*App, error) {
	if paths == nil {
		return nil, errors.New("paths cannot be nil")
	}
	if registrar == nil {
		return nil, errors.New("registrar cannot be nil")
	}
	if bundler == nil {
		return nil, errors.New("bundler cannot be nil")
	}
	if stack == nil {
		return nil, errors.New("stack cannot be nil")
	}

	return &App{
		wf:        wf,
		paths:     paths,
		registrar: registrar,
		bundler:   bundler,
		stack:     stack,
	}, nil
}

func (a *App) NewWorkflowDeployer(ctx context.Context, stackName string) (*deploy.WorkflowDeployer, error) {
	return deploy.NewWorkflowDeployer(
		ctx,
		a.wf,
		a.stack,
		a.registrar,
		a.bundler,
		a.paths,
		stackName,
	)
}

func (a *App) GetStack(ctx context.Context, stackName string) (stack.IStack, error) {
	pulumiPath, err := a.paths.Pulumi()
	if err != nil {
		return nil, err
	}

	err = a.stack.Init(
		ctx,
		stackName,
		a.wf.Id,
		pulumiPath,
		func(ctx *pulumi.Context) error {
			return nil
		},
	)
	if err != nil {
		return nil, err
	}
	return a.stack, nil
}

func (a *App) GetWorkflow() schema.Workflow {
	return a.wf
}

func (a *App) GetContainerRunner(task *task.Task, projectName, stackName string) (runner.ContainerRunner, error) {
	return runner.NewContainerRunner(task, projectName, stackName, a.wf.Config.Region[a.wf.Config.Container.Cloud])
}
