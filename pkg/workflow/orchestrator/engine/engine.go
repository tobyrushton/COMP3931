package engine

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/config"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/dag"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

type Engine struct {
	ctx context.Context

	runnerFactory runner.RunnerFactory

	dag   *dag.DAG
	tasks map[string]task.Task

	config config.Config

	// keeps track of how many dependencies of each task are yet to complete
	depsCounts map[string]*atomic.Int32

	stateMu sync.Mutex
	state   map[string]any
}

func New(
	ctx context.Context,
	runnerFactory runner.RunnerFactory,
	bucketFactory bucket.BucketFactory,
	dag *dag.DAG,
	tasks map[string]task.Task,
	config config.Config,
) *Engine {
	// initialise depsCounts based on the DAG structure
	depsCounts := make(map[string]*atomic.Int32)
	for id, node := range dag.Nodes {
		depCount := &atomic.Int32{}
		depCount.Store(int32(len(node.DepondsOn)))
		depsCounts[id] = depCount
	}

	return &Engine{
		ctx:           ctx,
		runnerFactory: runnerFactory,
		config:        config,
		dag:           dag,
		tasks:         tasks,
		depsCounts:    depsCounts,
	}
}

func (e *Engine) Run() error {
	return e.execute(e.dag.Nodes[e.dag.StartId], nil)
}

func (e *Engine) execute(node *dag.DAGNode, inputs map[string]any) error {
	task := e.tasks[node.Id]

	runner, err := e.runnerFactory(&task, e.config.ProjectName, e.config.StackName)
	if err != nil {
		return err
	}

	outputs, err := runner.Run(e.ctx, inputs)

	e.stateMu.Lock()
	e.state[node.Id] = outputs
	e.stateMu.Unlock()

	return e.executeSuccessors(node)
}

func (e *Engine) executeSuccessors(node *dag.DAGNode) error {
	if node.Successors == nil || len(*node.Successors) == 0 {
		return nil
	}

	var wg sync.WaitGroup

	wg.Wait()

	for _, taskId := range *node.Successors {
		wg.Add(1)
		go func() {
			defer wg.Done()

			depsCount := e.depsCounts[taskId]
			remaining := depsCount.Add(-1)
			if remaining != 0 {
				return
			}

			successorNode := e.dag.Nodes[taskId]

			if successorNode.Scatter != nil {
				err := e.scatter()
				if err != nil {
					return
				}
			}
			err := e.execute(successorNode, nil)
			if err != nil {
				return
			}

		}()
	}

	return nil
}

func (e *Engine) scatter() error {
	return nil
}
