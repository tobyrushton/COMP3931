package engine

import (
	"context"

	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/config"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/dag"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

type Engine struct {
	ctx context.Context

	runnerFactory runner.RunnerFactory
	bucketFactory bucket.BucketFactory

	dag   *dag.DAG
	tasks map[string]task.Task

	config      config.Config
	workerCount int
}

func New(
	ctx context.Context,
	runnerFactory runner.RunnerFactory,
	bucketFactory bucket.BucketFactory,
	config config.Config,
	workerCount int,
) *Engine {
	return &Engine{
		ctx:           ctx,
		bucketFactory: bucketFactory,
		workerCount:   workerCount,
		runnerFactory: runnerFactory,
		config:        config,
	}
}
