package dag

import "github.com/tobyrushton/COMP3931/pkg/schema"

type DAG struct {
	StartId string
	Nodes   map[string]schema.Task
}

func New(wf schema.Workflow) *DAG {
	startId := ""
	nodes := make(map[string]schema.Task)

	for _, task := range wf.Tasks {
		nodes[task.Id] = task

		cfg := task.Config.GetBaseConfig()
		if cfg.Start != nil && *cfg.Start {
			startId = task.Id
		}
	}

	return &DAG{
		StartId: startId,
		Nodes:   nodes,
	}
}
