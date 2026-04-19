package dag

import "github.com/tobyrushton/COMP3931/pkg/schema"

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

	ScatterDepth int
	CollectFrom  string
}

func New(wf schema.Workflow) *DAG {
	startId := ""
	nodes := make(map[string]*DAGNode)

	for _, task := range wf.Tasks {
		cfg := task.Config.GetBaseConfig()

		nodes[task.Id] = &DAGNode{
			Id:         task.Id,
			Successors: cfg.Successors,
			Outputs:    task.Outputs,
			Inputs:     task.Inputs,
			Follow:     cfg.Follow,
			Scatter:    cfg.Scatter,
		}

		if cfg.Start != nil && *cfg.Start {
			startId = task.Id
		}
	}

	for _, node := range nodes {
		if node.Successors != nil {
			for _, successor := range *node.Successors {
				nodes[successor].DependsOn = append(nodes[successor].DependsOn, node.Id)
			}
		}
		if node.Follow != nil {
			nodes[*node.Follow].Followers = append(nodes[*node.Follow].Followers, node.Id)
		}
	}

	resolveScatterDepth(nodes[startId], nodes, 0)

	return &DAG{
		StartId: startId,
		Nodes:   nodes,
	}
}

func resolveScatterDepth(scatterNode *DAGNode, nodes map[string]*DAGNode, depth int) {
	scatterNode.ScatterDepth = depth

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
