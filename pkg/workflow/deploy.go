package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type registrar func(*pulumi.Context, string) (registry.Registry, error)

type bundler func(string, string, string) (string, error)

type WorkflowDeployer struct {
	schema schema.Schema

	registrar registrar
	bundler   bundler

	outDir string
}

func NewWorkflowDeployer(schema schema.Schema, registrar registrar, bundler bundler, outDir string) (*WorkflowDeployer, error) {
	if registrar == nil {
		return nil, errors.New("registrar cannot be nil")
	}
	if bundler == nil {
		return nil, errors.New("bundler cannot be nil")
	}

	return &WorkflowDeployer{
		schema:    schema,
		registrar: registrar,
		bundler:   bundler,
		outDir:    outDir,
	}, nil
}

func (w *WorkflowDeployer) Deploy(ctx context.Context, stackName string) error {
	stack, err := w.getStack(ctx, stackName, w.deployInfra())
	if err != nil {
		return err
	}

	result, err := stack.Up(ctx, optup.ProgressStreams(os.Stdout))
	if err != nil {
		return err
	}
	fmt.Printf("\nDeploy result: %s\n", result.Summary.Result)
	for k, v := range result.Outputs {
		fmt.Printf("  %s = %v\n", k, v.Value)
	}

	return nil
}

func (w *WorkflowDeployer) Destroy(ctx context.Context, stackName string) error {
	stack, err := w.getStack(ctx, stackName, w.deployInfra())
	if err != nil {
		return err
	}

	result, err := stack.Destroy(ctx, optdestroy.ProgressStreams(os.Stdout))
	if err != nil {
		return err
	}
	fmt.Printf("\nDestroy result: %s\n", result.Summary.Result)
	return nil
}

func (w *WorkflowDeployer) deployInfra() func(ctx *pulumi.Context) error {
	return func(ctx *pulumi.Context) error {
		grouped := groupByProvider(w.schema.Tasks)

		for provider, tasks := range grouped {
			if err := w.deployToProvider(ctx, provider, tasks); err != nil {
				return err
			}
		}

		return nil
	}
}

func (w *WorkflowDeployer) deployToProvider(ctx *pulumi.Context, provider string, tasks []schema.Task) error {
	reg, err := w.registrar(ctx, provider)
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
	// bundle the function code
	bundlePath, err := w.bundler(task.Config.Path, w.outDir, task.Config.Runtime)
	if err != nil {
		return err
	}

	inp := pulumi.NewFileArchive(bundlePath)

	// register the function with the provider's registry
	return reg.DeployFunction(
		ctx,
		inp,
		task.Id,
		task.Config.Runtime,
		"./",
	)
}

func (w *WorkflowDeployer) getStack(ctx context.Context, stackName string, deployFunc func(*pulumi.Context) error) (*auto.Stack, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("Failed to get working directory: %w", err)
	}

	s, err := auto.UpsertStackInlineSource(ctx, stackName, w.schema.Id, deployFunc,
		auto.EnvVars(map[string]string{
			"PULUMI_BACKEND_URL":       "file://" + cwd + "/pulumi-state",
			"PULUMI_CONFIG_PASSPHRASE": "tmp",
		}),
	)

	if err != nil {
		return nil, err
	}

	s.SetConfig(ctx, "aws:region", auto.ConfigValue{Value: w.schema.Config.Region})

	if err := s.Workspace().InstallPlugin(ctx, "aws", "v7.24.0"); err != nil {
		return nil, err
	}

	return &s, nil
}

func groupByProvider(tasks []schema.Task) map[string][]schema.Task {
	providers := make(map[string][]schema.Task)
	for _, task := range tasks {
		providers[task.Config.Cloud] = append(providers[task.Config.Cloud], task)
	}
	return providers
}
