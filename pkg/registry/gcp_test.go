package registry

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

func TestGCPBucketCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newGCPRegistry(ctx, "test", "test", "europe-west1")
		if err != nil {
			return err
		}

		res, err := r.DeployBucket(ctx, "test1")
		if err != nil {
			return err
		}

		assert.Contains(t, res, "test-test-test1-bucket")

		ep := ctx.GetCurrentExportMap()

		_, exists := ep["test-test-test1-bucket"]
		assert.True(t, exists)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestGCPFunctionBucketCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newGCPRegistry(ctx, "test", "test", "europe-west1")
		if err != nil {
			return err
		}

		err = r.initFunctionBucket(ctx)
		if err != nil {
			return err
		}
		assert.NotNil(t, r.functionBucket)

		// check that the bucket is not recreated
		b := r.functionBucket

		err = r.initFunctionBucket(ctx)
		if err != nil {
			return err
		}

		assert.Same(t, b, r.functionBucket)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestGCPFunctionCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newGCPRegistry(ctx, "test", "test", "europe-west1")
		if err != nil {
			return err
		}

		res, err := r.DeployFunction(
			ctx,
			pulumi.NewFileArchive("./testdata/function.zip"),
			"test1",
			&schema.FunctionConfig{
				BaseConfig: schema.BaseConfig{
					Memory: 128,
				},
				Timeout: 60,
			},
			nil,
		)
		if err != nil {
			return err
		}

		assert.Contains(t, res, "test-test-test1-url")

		ep := ctx.GetCurrentExportMap()

		_, exists := ep["test-test-test1-url"]
		assert.True(t, exists)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestInitRegistry(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newGCPRegistry(ctx, "test", "test", "europe-west1")
		if err != nil {
			return err
		}

		err = r.initArtifcatRegistry(ctx)
		if err != nil {
			return err
		}
		assert.NotNil(t, r.repo)

		// check it has not been recreated
		repo := r.repo

		err = r.initArtifcatRegistry(ctx)
		if err != nil {
			return err
		}

		assert.Same(t, repo, r.repo)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestDeployContainer(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newGCPRegistry(ctx, "test", "test", "europe-west1")
		if err != nil {
			return err
		}

		t.Setenv("GO_UNIT_TEST", "true")

		res, err := r.DeployContainer(
			ctx,
			"test1",
			&schema.ContainerConfig{
				BaseConfig: schema.BaseConfig{
					Memory: 256,
					Cloud:  "gcp",
				},
				CPU:     "1",
				Context: "./",
			},
			nil,
		)
		if err != nil {
			return err
		}

		assert.Contains(t, res, "test-test-test1-job")

		ep := ctx.GetCurrentExportMap()

		_, exists := ep["test-test-test1-job"]
		assert.True(t, exists)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestDeployContainerWithImage(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newGCPRegistry(ctx, "test", "test", "europe-west1")
		if err != nil {
			return err
		}

		t.Setenv("GO_UNIT_TEST", "true")

		res, err := r.DeployContainer(
			ctx,
			"test1",
			&schema.ContainerConfig{
				BaseConfig: schema.BaseConfig{
					Memory: 256,
					Cloud:  "gcp",
				},
				CPU:         "1",
				Context:     "./",
				DockerImage: new("my-image:latest"),
			},
			nil,
		)
		if err != nil {
			return err
		}

		assert.Contains(t, res, "test-test-test1-job")

		ep := ctx.GetCurrentExportMap()

		_, exists := ep["test-test-test1-job"]
		assert.True(t, exists)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}
