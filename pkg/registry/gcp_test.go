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

		err = r.DeployBucket(ctx, "test1")
		if err != nil {
			return err
		}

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

		err = r.DeployFunction(
			ctx,
			pulumi.NewFileArchive("./testdata/function.zip"),
			"test1",
			&schema.FunctionConfig{
				BaseConfig: schema.BaseConfig{
					Memory: 128,
				},
				Timeout: 60,
			})
		if err != nil {
			return err
		}

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}
