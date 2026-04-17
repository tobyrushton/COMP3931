package schema

import (
	"errors"
	"fmt"
)

// we need to validate that our graph meets a few requirements:
//   - that it is a DAG
//   - that all tasks have a path
//   - that scatter tasks have a valid output to scatter on
func validateDAG(schema *Workflow) error {
	v := make(map[string]interface{}) // track our visited nodes
	c := make(map[string]interface{}) // track our current path for cycle detection
	t := make(map[string]Task)        // map of tasks to be used as an easy lookup

	var start *Task
	// validate that we only have 1 start point
	for _, task := range schema.Tasks {
		t[task.Id] = task
		cfg := task.Config.GetBaseConfig()
		if cfg.Start != nil && *cfg.Start {
			if start != nil {
				return errors.New("multiple start tasks found")
			}
			start = &task
		}
	}
	if start == nil {
		return errors.New("no start task found")
	}

	if _, visited := v[start.Id]; !visited {
		if err := dfs(*start, t, c, v); err != nil {
			return err
		}
	}

	// check that there are no unvisited nodes, which would indicate that there are tasks with no path from the start
	for _, task := range schema.Tasks {
		if _, visited := v[task.Id]; !visited {
			return fmt.Errorf("task with no path from start: %s", task.Id)
		}
	}

	return nil
}

// dfs function that looks for a cycle, will return error if cycle or other issue found.
// also when a property scatters, ensures that the output it scatters on is valid.
func dfs(
	task Task,
	t map[string]Task,
	c, v map[string]interface{},
) error {
	// validate that the scatter exists
	cfg := task.Config.GetBaseConfig()
	if cfg.Scatter != nil {
		if pred, exists := t[cfg.Scatter.TaskId]; exists {
			outputExists := false
			for _, output := range pred.Outputs {
				if output.Id == cfg.Scatter.OutputId {
					outputExists = true
					if output.Type != "array" {
						return fmt.Errorf("scatter output must be of type array: %s", cfg.Scatter.OutputId)
					}
					break
				}
			}
			if !outputExists {
				return fmt.Errorf("scatter output does not exist: %s", cfg.Scatter.OutputId)
			}
		} else {
			return fmt.Errorf("scatter task does not exist: %s", cfg.Scatter.TaskId)
		}

	}

	// validate that if a follow is set, that the task it follows exists and is also a scatter
	if cfg.Follow != nil {
		if pred, exist := t[*cfg.Follow]; exist {
			predCfg := pred.Config.GetBaseConfig()
			if predCfg.Scatter == nil {
				return fmt.Errorf("follow task must be a scatter: %s", *cfg.Follow)
			}
		} else {
			return fmt.Errorf("follow task does not exist: %s", *cfg.Follow)
		}
	}

	if _, visited := v[task.Id]; visited {
		return nil
	}
	if _, onPath := c[task.Id]; onPath {
		return errors.New("cycle detected in graph")
	}

	if cfg.Successors != nil {
		c[task.Id] = struct{}{}

		for _, successor := range *cfg.Successors {
			if _, exists := t[successor]; !exists {
				return fmt.Errorf("successor task does not exist: %s", successor)
			}

			if err := dfs(t[successor], t, c, v); err != nil {
				return err
			}
		}

		delete(c, task.Id)
	}
	v[task.Id] = struct{}{}

	return nil
}

func validateRegions(schema *Workflow) error {
	providers := make(map[CloudProvider]struct{})

	for _, task := range schema.Tasks {
		cfg := task.Config.GetBaseConfig()
		providers[cfg.Cloud] = struct{}{}
	}

	for provider := range providers {
		if _, exists := schema.Config.Region[provider]; !exists {
			return fmt.Errorf("region for provider %s not specified in config", provider)
		}
	}

	return nil
}
