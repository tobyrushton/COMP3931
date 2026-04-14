package registry

import (
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/require"
)

func TestGCPBucketCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newGCPRegistry(ctx, nil, "test", "test", "europe-west1")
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
