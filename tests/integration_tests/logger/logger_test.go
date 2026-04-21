//go:build integration
// +build integration

package logger

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/storage"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/paths"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/logger"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
	"google.golang.org/api/iterator"
)

const projectName = "logger-test"

func TestAWSLogger(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	assert.NoError(t, err)

	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()
	os.Args = []string{filepath.Join(cwd, "test.exe")}

	paths, err := paths.New()
	assert.NoError(t, err)

	statePath, err := paths.Pulumi()
	assert.NoError(t, err)

	stack := stack.NewStack()

	err = stack.Init(
		t.Context(),
		"aws",
		projectName,
		statePath,
		func(ctx *pulumi.Context) error {
			awsRegistry, err := registry.NewRegistry(
				ctx,
				schema.CloudProviderAWS,
				projectName,
				"aws",
				"eu-west-1",
			)
			if err != nil {
				return err
			}

			_, err = awsRegistry.DeployBucket(ctx, "test")
			return err
		},
	)
	assert.NoError(t, err)

	stack.Cancel(t.Context())

	_, err = stack.Up(t.Context(), optup.ProgressStreams(os.Stdout))
	assert.NoError(t, err)

	bucket, err := bucket.NewBucket(
		t.Context(),
		schema.CloudProviderAWS,
		"logger-test-aws-test-bucket",
		"eu-west-1",
	)
	assert.NoError(t, err)

	logger := logger.NewLogger(t.Context(), bucket, "logs", time.Duration(1)*time.Second)
	l := slog.New(logger)
	l.Info("This is an info message")
	l.Error("This is an error message")

	time.Sleep(time.Duration(2) * time.Second)

	l.Info("2nd info message")
	time.Sleep(time.Duration(2) * time.Second)
	logger.Close()

	cfg, err := config.LoadDefaultConfig(t.Context(), config.WithRegion("eu-west-1"))
	assert.NoError(t, err)

	client := s3.NewFromConfig(cfg)

	res, err := client.ListObjectsV2(t.Context(), &s3.ListObjectsV2Input{
		Bucket: new("logger-test-aws-test-bucket"),
		Prefix: new("logs/"),
	})
	assert.NoError(t, err)
	assert.Len(t, res.Contents, 2)

	_, err = stack.Destroy(t.Context())
	assert.NoError(t, err)

	err = stack.RemoveStack(t.Context())
	assert.NoError(t, err)
}

func TestGCPLogger(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	assert.NoError(t, err)

	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()
	os.Args = []string{filepath.Join(cwd, "test.exe")}

	paths, err := paths.New()
	assert.NoError(t, err)

	statePath, err := paths.Pulumi()
	assert.NoError(t, err)

	stack := stack.NewStack()

	err = stack.Init(
		t.Context(),
		"gcp",
		projectName,
		statePath,
		func(ctx *pulumi.Context) error {
			gcpRegistry, err := registry.NewRegistry(
				ctx,
				schema.CloudProviderGCP,
				projectName,
				"gcp",
				"europe-west2",
			)
			if err != nil {
				return err
			}

			_, err = gcpRegistry.DeployBucket(ctx, "test")
			return err
		},
	)
	assert.NoError(t, err)

	stack.Cancel(t.Context())

	outputs, err := stack.Up(t.Context(), optup.ProgressStreams(os.Stdout))
	assert.NoError(t, err)

	bucketName := ""
	for k, v := range outputs.Outputs {
		if strings.Contains(k, "bucket") {
			bucketName = v.Value.(string)
			break
		}
	}
	assert.NotEmpty(t, bucketName)

	bucket, err := bucket.NewBucket(
		t.Context(),
		schema.CloudProviderGCP,
		bucketName,
		"europe-west2",
	)
	assert.NoError(t, err)
	defer bucket.Close()

	logger := logger.NewLogger(t.Context(), bucket, "logs", time.Duration(1)*time.Second)
	l := slog.New(logger)
	l.Info("This is an info message")
	l.Error("This is an error message")

	time.Sleep(time.Duration(2) * time.Second)

	l.Info("2nd info message")
	time.Sleep(time.Duration(2) * time.Second)
	logger.Close()

	client, err := storage.NewClient(t.Context())
	assert.NoError(t, err)
	defer client.Close()

	it := client.Bucket(bucketName).Objects(t.Context(), &storage.Query{
		Prefix: "logs/",
	})
	count := 0
	for {
		_, err := it.Next()
		if err == iterator.Done {
			break
		}
		assert.NoError(t, err)
		count++
	}
	assert.Equal(t, 2, count)

	_, err = stack.Destroy(t.Context())
	assert.NoError(t, err)

	err = stack.RemoveStack(t.Context())
	assert.NoError(t, err)
}

func TestMain(t *testing.M) {
	c := t.Run()

	// clean up the workflow file
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Failed to get current working directory: %v\n", err)
		os.Exit(1)
	}

	os.RemoveAll(cwd + "/.workflow")
	os.Exit(c)
}
