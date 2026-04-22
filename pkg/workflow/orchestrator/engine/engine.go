package engine

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/config"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/dag"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
	"golang.org/x/sync/errgroup"
)

type Engine struct {
	ctx       context.Context
	cancelCtx context.CancelCauseFunc

	runnerFactory runner.RunnerFactory

	dag   *dag.DAG
	tasks map[string]task.Task

	config config.Config

	// of type map[taskId]*dag.DepTracker
	depTrackers sync.Map

	stateMu sync.Mutex
	state   map[string]map[string]any

	log *slog.Logger
}

func New(
	ctx context.Context,
	runnerFactory runner.RunnerFactory,
	d *dag.DAG,
	tasks map[string]task.Task,
	config config.Config,
	log *slog.Logger,
) *Engine {
	ctx, cancel := context.WithCancelCause(ctx)

	e := &Engine{
		ctx:           ctx,
		cancelCtx:     cancel,
		runnerFactory: runnerFactory,
		config:        config,
		dag:           d,
		tasks:         tasks,
		state:         make(map[string]map[string]any),
		log:           log,
	}

	// here we add all of our static depdencies to the trackers.
	for id, node := range e.dag.Nodes {
		tracker := e.getOrCreateTracker(id)
		for _, depId := range node.DependsOn {
			dep := e.dag.Nodes[depId]
			if dep.Scatter == nil && dep.Follow == nil {
				tracker.Expect(pathKey(depId, []int{}))
			}
		}
	}

	return e
}

func (e *Engine) Run() error {
	e.log.Info("workflow started", slog.Time("start_time", time.Now()))
	startNode := e.dag.Nodes[e.dag.StartId]
	startNode.AddEntries(1)
	return e.execute(startNode, nil, []int{})
}

func (e *Engine) exec(node *dag.DAGNode, inputs map[string]any) (map[string]any, error) {
	task := e.tasks[node.Id]

	bucketInps := map[string]any{}
	bucketInps["bucketName"] = e.config.Bucket.BucketName
	bucketInps["bucketRegion"] = e.config.Bucket.BucketRegion
	bucketInps["bucketType"] = e.config.Bucket.BucketType
	maps.Copy(bucketInps, inputs)

	runner, err := e.runnerFactory(&task, e.config.ProjectName, e.config.StackName, node.Region)
	if err != nil {
		return nil, err
	}

	return runner.Run(e.ctx, bucketInps)
}

func (e *Engine) execute(node *dag.DAGNode, inputs map[string]any, path []int) error {
	// this node is collecting
	if node.Scatter == nil && node.Follow == nil && node.CollectFrom != "" {
		path = path[:len(path)-e.dag.Nodes[node.CollectFrom].ScatterDepth]
	}

	key := pathKey(node.Id, path)

	startTime := time.Now()

	log := e.log.With(
		slog.String("id", key),
		slog.String("task_id", node.Id),
	)

	inps, err := e.gatherInputs(node, path)
	if err != nil {

		return err
	}
	maps.Copy(inps, inputs)

	log.Info(
		"executing node",
		slog.Any("inputs", inps),
		slog.Time("start_time", startTime),
	)

	outputs, err := e.exec(node, inps)
	if err != nil {
		log.Error(
			"error executing node",
			slog.String("error_msg", err.Error()),
			slog.Time("finish_time", time.Now()),
			slog.Duration("duration", time.Duration(time.Since(startTime).Seconds()*float64(time.Second))),
		)
		return err
	}
	log.Info(
		"finished executing node",
		slog.Any("outputs", outputs),
		slog.Time("finish_time", time.Now()),
		slog.Duration("duration", time.Duration(time.Since(startTime).Seconds()*float64(time.Second))),
	)

	e.stateMu.Lock()
	e.state[key] = outputs
	e.stateMu.Unlock()

	done := node.MarkFinished()
	select {
	case <-done:
	case <-e.ctx.Done():
		return context.Cause(e.ctx)
	}

	return e.executeSuccessors(node, path)
}

func (e *Engine) executeSuccessors(node *dag.DAGNode, path []int) error {
	if node.Successors == nil || len(*node.Successors) == 0 {
		return nil
	}
	e.log.Info(
		"executing successors",
		slog.String("id", pathKey(node.Id, path)),
	)

	var wg errgroup.Group

	for _, taskId := range *node.Successors {
		key := e.getDepTrackerKey(node, taskId, path)
		successor := e.dag.Nodes[taskId]
		// this node is following so need to update the deps of the next node
		if successor.Follow != nil && *successor.Follow != node.Id {
			// skip as this is not on the branch of our continue
			continue
		}
		if successor.Follow != nil {
			for _, successorId := range *successor.Successors {
				key := e.getDepTrackerKey(successor, successorId, path)

				tracker := e.getOrCreateTracker(key)
				tracker.Expect(pathKey(successor.Id, path))
			}
		}

		wg.Go(func() error {

			tracker := e.getOrCreateTracker(key)
			if !tracker.MarkComplete(pathKey(node.Id, path)) {
				fmt.Println("not ready", key)
				// this is not an error case, just means task isn't ready yet
				return nil
			}

			// for nodes that have dynamic and static deps, the dep tracker won't be keyed for static deps,
			// so instead we can just wait for them to all complete first.
			for _, depId := range successor.DependsOn {
				dep := e.dag.Nodes[depId]
				if dep.Scatter == nil && dep.Follow == nil {
					dep.Wait()
				}
			}

			if successor.Scatter != nil {
				return e.withCancel(e.scatter(successor, path))
			}

			successor.AddEntries(1)
			return e.withCancel(e.execute(successor, nil, path))
		})
	}

	return wg.Wait()
}

func (e *Engine) scatter(node *dag.DAGNode, path []int) error {
	keyId := pathKey(node.Scatter.TaskId, path)
	e.stateMu.Lock()
	outputs, exists := e.state[keyId]
	e.stateMu.Unlock()
	if !exists {
		return fmt.Errorf("no outputs ready for task: %s", keyId)
	}

	output, exists := outputs[node.Scatter.OutputId]
	if !exists {
		return fmt.Errorf("output %s not found for task: %s", node.Scatter.OutputId, node.Scatter.TaskId)
	}

	outputList, ok := output.([]any)
	if !ok {
		return fmt.Errorf("output %s from task %s is not a list", node.Scatter.OutputId, node.Scatter.TaskId)
	}

	var wg errgroup.Group

	node.AddEntries(len(outputList))

	for i, output := range outputList {
		if node.Successors != nil {
			for _, successorId := range *node.Successors {
				key := e.getDepTrackerKey(node, successorId, append(path, i))

				tracker := e.getOrCreateTracker(key)
				tracker.Expect(pathKey(node.Id, append(path, i)))
			}
		}

		wg.Go(func() error {
			inps := map[string]any{
				"item": output,
			}
			return e.withCancel(e.execute(node, inps, append(path, i)))
		})
	}

	return wg.Wait()
}

func (e *Engine) getOrCreateTracker(taskId string) *dag.DepTracker {
	t := dag.NewDepTracker()
	actual, _ := e.depTrackers.LoadOrStore(taskId, t)
	return actual.(*dag.DepTracker)
}

func (e *Engine) getDepTrackerKey(node *dag.DAGNode, taskId string, path []int) string {
	successor := e.dag.Nodes[taskId]

	if (successor.Scatter != nil && successor.Scatter.TaskId == node.Id) ||
		(successor.Follow != nil && *successor.Follow == node.Id) {
		return pathKey(taskId, path)
	}

	if len(path) < node.ScatterDepth {
		return pathKey(taskId, path)
	}
	return pathKey(taskId, path[:len(path)-node.ScatterDepth])
}

func (e *Engine) gatherInputs(node *dag.DAGNode, path []int) (map[string]any, error) {
	inputs := make(map[string]any)

	for _, input := range node.Inputs {
		task := e.dag.Nodes[input.TaskId]
		// this means that the task name is going to be it's root
		//  as this task has not branched at all
		if task.Scatter == nil && task.Follow == nil {
			e.stateMu.Lock()
			outputs, exists := e.state[input.TaskId]
			e.stateMu.Unlock()
			if !exists {
				return nil, fmt.Errorf("no outputs ready for task: %s", input.TaskId)
			}

			output, exists := outputs[input.OutputId]
			if !exists {
				return nil, fmt.Errorf("output %s not found for task: %s", input.OutputId, input.TaskId)
			}
			inputs[input.OutputId] = output
			continue
		}

		taskKey := pathKey(input.TaskId, path)

		e.stateMu.Lock()
		outputs, exists := e.state[taskKey]
		e.stateMu.Unlock()
		if exists {
			output, exists := outputs[input.OutputId]
			if !exists {
				return nil, fmt.Errorf("output %s not found for task: %s", input.OutputId, taskKey)
			}
			inputs[input.OutputId] = output
			continue
		}

		// when collecting as we have gone down the path, we need to combine all whose prefix is in the path.
		inp := make([]any, 0)
		e.stateMu.Lock()
		for k, v := range e.state {
			if strings.HasPrefix(k, taskKey) {
				if output, exists := v[input.OutputId]; exists {
					inp = append(inp, output)
				} else {
					return nil, fmt.Errorf("output %s not found for task: %s", input.OutputId, taskKey)
				}
			}
		}
		e.stateMu.Unlock()
		if len(inp) == 0 {
			fmt.Println(node.Id, path, taskKey)
			return nil, fmt.Errorf("no outputs found for task: %s", taskKey)
		}
		inputs[input.OutputId] = inp
	}

	return inputs, nil
}

func (e *Engine) withCancel(err error) error {
	if err != nil {
		e.cancelCtx(err)
	}
	return err
}

func pathKey(taskId string, path []int) string {
	key := taskId
	for _, index := range path {
		key = fmt.Sprintf("%s:%d", key, index)
	}
	return key
}
