package dag

import (
	"sync"
	"sync/atomic"

	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type DAG struct {
	StartId string
	Nodes   map[string]*DAGNode
}

type DAGNode struct {
	Id string

	Successors *[]string
	Outputs    []schema.TaskOutput
	Inputs     []schema.TaskInput
	Follow     *string
	Scatter    *schema.TaskScatter
	DependsOn  []string
	Followers  []string

	// simply the region the node is deployed to
	Region string

	ScatterDepth int
	CollectFrom  string

	// this is for tracking the amount of the task that is operating.
	tasks    atomic.Int32
	finished atomic.Int32
	complete chan struct{}
	once     sync.Once
}

func New(wf schema.Workflow) *DAG {
	startId := ""
	nodes := make(map[string]*DAGNode)

	for _, task := range wf.Tasks {
		cfg := task.Config.GetBaseConfig()

		nodes[task.Id] = &DAGNode{
			Id:         task.Id,
			Region:     wf.Config.Region[cfg.Cloud],
			Successors: cfg.Successors,
			Outputs:    task.Outputs,
			Inputs:     task.Inputs,
			Follow:     cfg.Follow,
			Scatter:    cfg.Scatter,
			complete:   make(chan struct{}),
		}

		if cfg.Start != nil && *cfg.Start {
			startId = task.Id
		}
	}

	dependenants := make(map[string][]string)

	for _, node := range nodes {
		if node.Successors != nil {
			for _, successor := range *node.Successors {
				dependenants[successor] = append(dependenants[successor], node.Id)
			}
		}
		if node.Follow != nil {
			nodes[*node.Follow].Followers = append(nodes[*node.Follow].Followers, node.Id)
		}
	}

	for id, node := range nodes {
		if deps, ok := dependenants[id]; ok {
			node.DependsOn = deps
		}
	}

	// in error case won't have start node
	if len(nodes) > 0 {
		resolveScatterDepth(nodes[startId], nodes, 0)
	}

	return &DAG{
		StartId: startId,
		Nodes:   nodes,
	}
}

func resolveScatterDepth(scatterNode *DAGNode, nodes map[string]*DAGNode, depth int) {
	if depth > scatterNode.ScatterDepth {
		scatterNode.ScatterDepth = depth
	}

	if scatterNode.Successors != nil {
		for _, successorId := range *scatterNode.Successors {
			successor := nodes[successorId]
			if successor.Scatter != nil {
				if successor.Scatter.TaskId == scatterNode.Id {
					resolveScatterDepth(successor, nodes, depth+1)
				} else {
					successor.CollectFrom = scatterNode.Id
					resolveScatterDepth(successor, nodes, nodes[successor.Scatter.TaskId].ScatterDepth+1)
				}
			} else if successor.Follow == nil {
				successor.CollectFrom = scatterNode.Id
				resolveScatterDepth(successor, nodes, 0)
			} else {
				resolveScatterDepth(successor, nodes, depth)
			}
		}
	}
}

func (n *DAGNode) AddEntries(count int) {
	n.tasks.Add(int32(count))
}

func (n *DAGNode) MarkFinished() <-chan struct{} {
	n.finished.Add(1)

	if n.finished.Load() == n.tasks.Load() {
		n.once.Do(func() {
			close(n.complete)
		})
	}

	return n.complete
}

func (n *DAGNode) Wait() {
	<-n.complete
}
