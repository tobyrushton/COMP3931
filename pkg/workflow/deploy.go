package workflow

import (
	"context"
	"errors"
	"os"

	"github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

type registrar func(*pulumi.Context, string, string, string) (registry.Registry, error)

type bundler func(string, string, string) (string, error)

type WorkflowDeployer struct {
	wf schema.Workflow

	registrar registrar
	bundler   bundler
	stack     stack.IStack

	// directory where workflow files are kept.
	dir string
}

func NewWorkflowDeployer(
	ctx context.Context,
	wf schema.Workflow,
	stack stack.IStack,
	registrar registrar,
	bundler bundler,
	dir string,
	stackName string,
) (*WorkflowDeployer, error) {
	if registrar == nil {
		return nil, errors.New("registrar cannot be nil")
	}
	if bundler == nil {
		return nil, errors.New("bundler cannot be nil")
	}
	if stack == nil {
		return nil, errors.New("stack cannot be nill")
	}

	w := &WorkflowDeployer{
		wf:        wf,
		registrar: registrar,
		bundler:   bundler,
		dir:       dir,
		stack:     stack,
	}

	if err := w.stack.Init(
		ctx,
		stackName,
		w.wf.Id,
		w.dir+"/pulumi",
		w.deployInfra(),
	); err != nil {
		return nil, err
	}

	return w, nil
}

func (w *WorkflowDeployer) Deploy(ctx context.Context) (OutputMap, error) {
	result, err := w.stack.Up(ctx, optup.ProgressStreams(os.Stdout))
	if err != nil {
		return nil, err
	}

	outputs := make(OutputMap)

	for _, task := range w.wf.Tasks {
		cfg := task.Config.GetBaseConfig()
		output, err := NewTaskOutput(result.Outputs, task.Id, cfg.Cloud, task.Type)
		if err != nil {
			return nil, err
		}
		outputs[task.Id] = *output
	}

	return outputs, nil
}

func (w *WorkflowDeployer) Destroy(ctx context.Context) error {
	_, err := w.stack.Destroy(ctx, optdestroy.ProgressStreams(os.Stdout))
	return err
}

func (w *WorkflowDeployer) deployInfra() func(ctx *pulumi.Context) error {
	return func(ctx *pulumi.Context) error {
		grouped := groupByProvider(w.wf.Tasks)

		for provider, tasks := range grouped {
			if err := w.deployToProvider(ctx, provider, tasks); err != nil {
				return err
			}
		}

		return nil
	}
}

func (w *WorkflowDeployer) deployToProvider(ctx *pulumi.Context, provider string, tasks []schema.Task) error {
	reg, err := w.registrar(ctx, provider, w.wf.Id, w.stack.Name())
	if err != nil {
		return err
	}

	for _, task := range tasks {
		if err := w.deployTask(ctx, reg, task); err != nil {
			return err
		}
	}

	return nil
}

func (w *WorkflowDeployer) deployTask(ctx *pulumi.Context, reg registry.Registry, task schema.Task) error {
	switch cfg := task.Config.(type) {
	case *schema.FunctionConfig:
		path, handler := cfg.GetPathAndHandler()

		// bundle the function code
		bundlePath, err := w.bundler(path, w.dir+"/out/"+task.Id, cfg.Runtime)
		if err != nil {
			return err
		}

		inp := pulumi.NewFileArchive(bundlePath)
		// register the function with the provider's registry
		return reg.DeployFunction(
			ctx,
			inp,
			task.Id,
			cfg.Runtime,
			handler,
		)
	case *schema.ContainerConfig:
		df := ""
		if cfg.Dockerfile != nil {
			df = *cfg.Dockerfile
		}
		return reg.DeployContainer(
			ctx,
			cfg.Context,
			df,
			task.Id,
		)
	default:
		return errors.New("unsupported task config type")
	}
}

func groupByProvider(tasks []schema.Task) map[string][]schema.Task {
	providers := make(map[string][]schema.Task)
	for _, task := range tasks {
		cfg := task.Config.GetBaseConfig()
		providers[cfg.Cloud] = append(providers[cfg.Cloud], task)
	}
	return providers
}
