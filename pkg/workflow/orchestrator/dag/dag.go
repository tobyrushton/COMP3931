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
	Follow     *string
	Scatter    *schema.TaskScatter
	DepondsOn  []string
	Followers  []string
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
				nodes[successor].DepondsOn = append(nodes[successor].DepondsOn, node.Id)
			}
		}
		if node.Follow != nil {
			nodes[*node.Follow].Followers = append(nodes[*node.Follow].Followers, node.Id)
		}
	}

	return &DAG{
		StartId: startId,
		Nodes:   nodes,
	}
}
