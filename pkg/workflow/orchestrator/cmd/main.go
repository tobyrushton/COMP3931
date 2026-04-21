package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/tobyrushton/COMP3931/pkg/schema"
	b "github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/config"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/dag"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/engine"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/input"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/logger"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/runner"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

func main() {
	schemaJson := os.Getenv("SCHEMA")
	if schemaJson == "" {
		panic("SCHEMA environment variable is not set")
	}

	var schema schema.Workflow
	if err := json.Unmarshal([]byte(schemaJson), &schema); err != nil {
		panic("Failed to unmarshal SCHEMA environment variable: " + err.Error())
	}

	stackName := os.Getenv("STACK_NAME")
	if stackName == "" {
		panic("STACK_NAME environment variable is not set")
	}

	exports := os.Getenv("EXPORTS")
	if exports == "" {
		panic("EXPORTS environment variable is not set")
	}

	var exportMap map[string]any
	if err := json.Unmarshal([]byte(exports), &exportMap); err != nil {
		panic("Failed to unmarshal EXPORTS environment variable: " + err.Error())
	}

	bucket, err := input.NewBucket(exportMap, schema.Config.Bucket, schema.Config.Region[schema.Config.Bucket])
	if err != nil {
		panic("Failed to create bucket input: " + err.Error())
	}

	tm := make(map[string]task.Task)
	for _, t := range schema.Tasks {
		task, err := task.NewTask(exportMap, t.Id, t.Config.GetBaseConfig().Cloud, t.Type)
		if err != nil {
			panic("Failed to create task: " + err.Error())
		}
		tm[t.Id] = *task
	}

	dag := dag.New(schema)

	cfg := config.Config{
		ProjectName: schema.Id,
		StackName:   stackName,
		Bucket: config.BucketConfig{
			BucketName:   bucket.Name,
			BucketRegion: bucket.Region,
			BucketType:   schema.Config.Bucket,
		},
	}

	ctx := context.Background()

	b, err := b.NewBucket(ctx, cfg.Bucket.BucketType, cfg.Bucket.BucketName, cfg.Bucket.BucketRegion)
	if err != nil {
		panic("failed to create bucket: " + err.Error())
	}

	bucketKey := fmt.Sprintf("%s/logs/%d", cfg.StackName, time.Now().Unix())
	logger := logger.NewLogger(ctx, b, bucketKey, time.Duration(60)*time.Second)
	l := slog.New(logger)

	e := engine.New(
		ctx,
		runner.NewRunner,
		dag,
		tm,
		cfg,
		l,
	)

	l.Info("starting engine")
	if err := e.Run(); err != nil {
		l.Error("error running workflow", slog.String("error_msg", err.Error()))
	}

	logger.Flush()
	logger.Close()
}
