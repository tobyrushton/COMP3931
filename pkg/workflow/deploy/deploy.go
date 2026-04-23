package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/paths"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

type WorkflowDeployer struct {
	wf schema.Workflow

	registrar registry.RegistryFactory
	bundler   bundler.Bundler
	stack     stack.IStack
	paths     paths.IPaths
}

func NewWorkflowDeployer(
	ctx context.Context,
	wf schema.Workflow,
	stack stack.IStack,
	registrar registry.RegistryFactory,
	bundler bundler.Bundler,
	paths paths.IPaths,
	stackName string,
) (*WorkflowDeployer, error) {
	if registrar == nil {
		return nil, errors.New("registrar cannot be nil")
	}
	if bundler == nil {
		return nil, errors.New("bundler cannot be nil")
	}
	if stack == nil {
		return nil, errors.New("stack cannot be nil")
	}
	if paths == nil {
		return nil, errors.New("paths cannot be nil")
	}

	w := &WorkflowDeployer{
		wf:        wf,
		registrar: registrar,
		bundler:   bundler,
		paths:     paths,
		stack:     stack,
	}

	pulumiDir, err := w.paths.Pulumi()
	if err != nil {
		return nil, err
	}

	if err := w.stack.Init(
		ctx,
		stackName,
		w.wf.Id,
		pulumiDir,
		w.deployInfra(),
	); err != nil {
		return nil, err
	}

	return w, nil
}

func (w *WorkflowDeployer) Deploy(ctx context.Context) (OutputMap, *BucketOutput, error) {
	// remove everything in old deployments to prevent stale files from being bundled and deployed
	path, err := w.paths.Stack(w.stack.Name())
	if err != nil {
		return nil, nil, err
	}
	os.RemoveAll(filepath.Join(path, "out"))

	result, err := w.stack.Up(ctx)
	if err != nil {
		return nil, nil, err
	}

	outputs := make(OutputMap)

	for _, t := range w.wf.Tasks {
		cfg := t.Config.GetBaseConfig()
		output, err := NewTaskOutput(result.Outputs, t.Id, cfg.Cloud, t.Type)
		if err != nil {
			return nil, nil, err
		}
		outputs[t.Id] = *output
	}

	bucket, err := NewBucketOutput(result.Outputs, w.wf.Config.Bucket, w.wf.Config.Region[w.wf.Config.Bucket])
	if err != nil {
		return nil, nil, err
	}

	return outputs, bucket, nil
}

func (w *WorkflowDeployer) Destroy(ctx context.Context) error {
	_, err := w.stack.Destroy(ctx)
	return err
}

func (w *WorkflowDeployer) deployInfra() func(ctx *pulumi.Context) error {
	return func(ctx *pulumi.Context) error {
		grouped := groupByProvider(w.wf.Tasks)
		// check that bucket and container provider are registered
		if _, ok := grouped[w.wf.Config.Bucket]; !ok {
			grouped[w.wf.Config.Bucket] = []schema.Task{}
		}
		if _, ok := grouped[w.wf.Config.Container.Cloud]; !ok {
			grouped[w.wf.Config.Container.Cloud] = []schema.Task{}
		}
		registries, err := w.getRegistries(ctx, grouped)
		if err != nil {
			return err
		}

		creds, err := w.getCredentials(ctx, registries)
		if err != nil {
			return err
		}

		outputs := make(map[string]pulumi.Output)
		for provider, tasks := range grouped {
			deployBucket := w.wf.Config.Bucket == provider

			if registryOutputs, err := w.deployToRegistry(ctx, registries[provider], tasks, deployBucket, creds); err != nil {
				return err
			} else {
				maps.Copy(outputs, registryOutputs)
			}
		}

		return w.deployEngine(ctx, outputs, registries, creds)
	}
}

func (w *WorkflowDeployer) deployToRegistry(ctx *pulumi.Context, registry registry.Registry, tasks []schema.Task, deployBucket bool, creds map[string]pulumi.StringOutput) (map[string]pulumi.Output, error) {
	outputs := make(map[string]pulumi.Output)
	for _, task := range tasks {
		taskOutputs, err := w.deployTask(ctx, registry, task, creds)
		if err != nil {
			return nil, err
		}
		maps.Copy(outputs, taskOutputs)
	}

	if deployBucket {
		if res, err := registry.DeployBucket(ctx, "workflow"); err != nil {
			return nil, err
		} else {
			maps.Copy(outputs, res)
		}
	}

	return outputs, nil
}

func (w *WorkflowDeployer) deployTask(ctx *pulumi.Context, reg registry.Registry, task schema.Task, creds map[string]pulumi.StringOutput) (map[string]pulumi.Output, error) {
	switch cfg := task.Config.(type) {
	case *schema.FunctionConfig:
		path, _ := cfg.GetPathAndHandler()

		dir, err := w.paths.Stack(w.stack.Name())
		if err != nil {
			return nil, err
		}

		// bundle the function code
		bundlePath, err := w.bundler(path, filepath.Join(dir, "out", task.Id), cfg.Runtime, cfg.Cloud)
		if err != nil {
			return nil, err
		}

		inp := pulumi.NewFileArchive(bundlePath)
		// register the function with the provider's registry
		return reg.DeployFunction(
			ctx,
			inp,
			task.Id,
			cfg,
			creds,
		)
	case *schema.ContainerConfig:
		return reg.DeployContainer(
			ctx,
			task.Id,
			cfg,
			creds,
		)
	default:
		return nil, errors.New("unsupported task config type")
	}
}

func (w *WorkflowDeployer) getRegistries(ctx *pulumi.Context, providerMap map[schema.CloudProvider][]schema.Task) (map[schema.CloudProvider]registry.Registry, error) {
	registries := make(map[schema.CloudProvider]registry.Registry)
	for provider := range providerMap {
		reg, err := w.registrar(ctx, provider, w.wf.Id, w.stack.Name(), w.wf.Config.Region[provider])
		if err != nil {
			return nil, err
		}
		registries[provider] = reg
	}
	return registries, nil
}

func (w *WorkflowDeployer) getCredentials(ctx *pulumi.Context, registries map[schema.CloudProvider]registry.Registry) (map[string]pulumi.StringOutput, error) {
	creds := make(map[string]pulumi.StringOutput)
	for _, reg := range registries {
		c, err := reg.GetCredentials(ctx)
		if err != nil {
			return nil, err
		}
		maps.Copy(creds, c)
	}
	return creds, nil
}

func (w *WorkflowDeployer) deployEngine(ctx *pulumi.Context, outputs map[string]pulumi.Output, registries map[schema.CloudProvider]registry.Registry, creds map[string]pulumi.StringOutput) error {
	inps := make(map[string]pulumi.StringOutput)
	maps.Copy(inps, creds)

	keys := make([]string, 0)
	vals := make([]any, 0)
	for k, v := range outputs {
		keys = append(keys, k)
		vals = append(vals, v)
	}

	inps["EXPORTS"] = pulumi.All(vals...).ApplyT(func(resolved []interface{}) string {
		exports := make(map[string]any)
		for i, v := range resolved {
			var value string
			switch val := v.(type) {
			case string:
				value = val
			case pulumi.ID:
				value = string(val)
			default:
				bytes, _ := json.Marshal(val)
				value = string(bytes)
			}
			exports[keys[i]] = value
		}
		bytes, _ := json.Marshal(exports)
		return string(bytes)
	}).(pulumi.StringOutput)

	schemaJson, _ := json.Marshal(w.wf)

	inps["SCHEMA"] = pulumi.String(string(schemaJson)).ToStringOutput()
	inps["STACK_NAME"] = pulumi.String(w.stack.Name()).ToStringOutput()

	reg := registries[w.wf.Config.Container.Cloud]
	_, err := reg.DeployContainer(ctx, "engine", &schema.ContainerConfig{
		BaseConfig: schema.BaseConfig{
			Cloud:  w.wf.Config.Container.Cloud,
			Memory: w.wf.Config.Container.Memory,
		},
		DockerImage: new("tobyrushton/engine-container:v1.1.4"),
		CPU:         w.wf.Config.Container.CPU,
		Context:     ".",
	}, inps)
	return err
}

func groupByProvider(tasks []schema.Task) map[schema.CloudProvider][]schema.Task {
	providers := make(map[schema.CloudProvider][]schema.Task)
	for _, task := range tasks {
		cfg := task.Config.GetBaseConfig()
		providers[cfg.Cloud] = append(providers[cfg.Cloud], task)
	}
	return providers
}
