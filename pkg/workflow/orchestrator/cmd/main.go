package main

import (
	"context"
	"encoding/json"
	"os"

	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/config"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/dag"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/engine"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/input"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

func main() {
	bucketJson := os.Getenv("BUCKET")
	if bucketJson == "" {
		panic("BUCKET environment variable is not set")
	}

	var bucket input.Bucket
	if err := json.Unmarshal([]byte(bucketJson), &bucket); err != nil {
		panic("Failed to unmarshal BUCKET environment variable: " + err.Error())
	}

	schemaJson := os.Getenv("SCHEMA")
	if schemaJson == "" {
		panic("SCHEMA environment variable is not set")
	}

	var schema schema.Workflow
	if err := json.Unmarshal([]byte(schemaJson), &schema); err != nil {
		panic("Failed to unmarshal SCHEMA environment variable: " + err.Error())
	}

	tasksJson := os.Getenv("TASKS")
	if tasksJson == "" {
		panic("TASKS environment variable is not set")
	}

	var tasks []task.Task
	if err := json.Unmarshal([]byte(tasksJson), &tasks); err != nil {
		panic("Failed to unmarshal TASKS environment variable: " + err.Error())
	}

	stackName := os.Getenv("STACK_NAME")
	if stackName == "" {
		panic("STACK_NAME environment variable is not set")
	}

	tm := make(map[string]task.Task)
	for _, t := range tasks {
		tm[t.Id] = t
	}

	dag := dag.New(schema)

	cfg := config.Config{
		ProjectName: schema.Id,
		StackName:   stackName,
		Bucket: config.BucketConfig{
			BucketName:   bucket.Name,
			BucketRegion: bucket.Region,
		},
	}

	e := engine.New(
		context.Background(),
		runner.NewRunner,
		dag,
		tm,
		cfg,
	)

	if err := e.Run(); err != nil {
		panic("Failed to run workflow: " + err.Error())
	}
}
