package schema

import "errors"

// we need to validate that our graph meets a few requirements:
//   - that it is a DAG
//   - that all tasks have a path
//   - that scatter tasks have a valid output to scatter on
func validateDAG(schema *Schema) error {
	v := make(map[string]interface{}) // track our visited nodes
	c := make(map[string]interface{}) // track our current path for cycle detection
	t := make(map[string]Task)        // map of tasks to be used as an easy lookup

	for _, task := range schema.Tasks {
		t[task.Id] = task
	}

	for _, task := range t {
		if _, visited := v[task.Id]; !visited {
			if dfs(task, t, c, v) {
				return errors.New("cycle detected in graph")
			}
		}
	}

	return nil
}

// dfs function that looks for a cycle, will return true if a cycle is found.
func dfs(
	task Task,
	t map[string]Task,
	c, v map[string]interface{},
) bool {
	if _, visited := v[task.Id]; visited {
		return false
	}
	if _, onPath := c[task.Id]; onPath {
		return true
	}

	c[task.Id] = struct{}{}

	for _, successor := range task.Config.Successors {
		if dfs(t[successor], t, c, v) {
			return true
		}
	}

	delete(c, task.Id)
	v[task.Id] = struct{}{}

	return false
}
