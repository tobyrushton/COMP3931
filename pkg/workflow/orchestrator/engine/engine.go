package engine

import (
	"context"
	"fmt"
	"sync"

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

	// of type map[taskId]*dag.DepTracker
	depTrackers sync.Map

	stateMu sync.Mutex
	state   map[string]map[string]any
}

func New(
	ctx context.Context,
	runnerFactory runner.RunnerFactory,
	d *dag.DAG,
	tasks map[string]task.Task,
	config config.Config,
) *Engine {
	e := &Engine{
		ctx:           ctx,
		runnerFactory: runnerFactory,
		config:        config,
		dag:           d,
		tasks:         tasks,
		state:         make(map[string]map[string]any),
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
	return e.execute(e.dag.Nodes[e.dag.StartId], nil, []int{})
}

func (e *Engine) exec(node *dag.DAGNode, inputs map[string]any) (map[string]any, error) {
	task := e.tasks[node.Id]

	runner, err := e.runnerFactory(&task, e.config.ProjectName, e.config.StackName)
	if err != nil {
		return nil, err
	}

	return runner.Run(e.ctx, inputs)
}

func (e *Engine) execute(node *dag.DAGNode, inputs map[string]any, path []int) error {
	// this node is following so need to update the deps of the next node
	if node.Follow != nil {
		for _, successorId := range *node.Successors {
			key := e.getDepTrackerKey(node, successorId, path)

			tracker := e.getOrCreateTracker(key)
			tracker.Expect(pathKey(node.Id, path))
		}
	}

	outputs, err := e.exec(node, inputs)
	if err != nil {
		return err
	}

	if node.Scatter == nil && node.Follow == nil && node.CollectFrom != "" {
		fmt.Printf("task %s, path %v\n", node.Id, path)
		path = path[:len(path)-e.dag.Nodes[node.CollectFrom].ScatterDepth]
	}

	key := pathKey(node.Id, path)

	e.stateMu.Lock()
	e.state[key] = outputs
	e.stateMu.Unlock()

	return e.executeSuccessors(node, path)
}

func (e *Engine) executeSuccessors(node *dag.DAGNode, path []int) error {
	if node.Successors == nil || len(*node.Successors) == 0 {
		return nil
	}

	var wg sync.WaitGroup

	for _, taskId := range *node.Successors {
		wg.Add(1)
		go func() {
			defer wg.Done()
			key := e.getDepTrackerKey(node, taskId, path)

			tracker := e.getOrCreateTracker(key)
			if !tracker.MarkComplete(pathKey(node.Id, path)) {
				return
			}

			successorNode := e.dag.Nodes[taskId]

			if successorNode.Scatter != nil {
				err := e.scatter(successorNode, path)
				if err != nil {
					fmt.Println(err)
					return
				}
				return
			}

			err := e.execute(successorNode, nil, path)
			if err != nil {
				return
			}
		}()
	}

	wg.Wait()

	return nil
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

	var wg sync.WaitGroup

	for i := range outputList {
		wg.Add(1)
		go func(i int, path []int) {
			defer wg.Done()

			for _, successorId := range *node.Successors {
				key := e.getDepTrackerKey(node, successorId, append(path, i))

				tracker := e.getOrCreateTracker(key)
				tracker.Expect(pathKey(node.Id, append(path, i)))
			}

			err := e.execute(node, nil, append(path, i))
			if err != nil {
				fmt.Println(err)
				return
			}
		}(i, path)
	}

	wg.Wait()

	return nil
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

	return pathKey(taskId, path[:len(path)-node.ScatterDepth])
}

func pathKey(taskId string, path []int) string {
	key := taskId
	for _, index := range path {
		key = fmt.Sprintf("%s:%d", key, index)
	}
	return key
}
