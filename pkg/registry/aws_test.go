package registry

import (
	"sync"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

func TestAWSBucketCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newAwsRegistry(ctx, "test", "test", "eu-west-1")
		if err != nil {
			return err
		}

		res, err := r.DeployBucket(ctx, "my-bucket")
		if err != nil {
			return err
		}

		assert.Contains(t, res, "test-test-my-bucket-bucket")

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestLambdaIAMRoleCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newAwsRegistry(ctx, "test", "test", "eu-west-1")
		if err != nil {
			return err
		}

		role, err := r.createLambdaRole(ctx, "test1")
		if err != nil {
			return err
		}

		assert.NotNil(t, role)

		wg := sync.WaitGroup{}
		wg.Add(1)

		pulumi.All(role.URN(), role.Name).ApplyT(func(all []interface{}) error {
			urn := all[0].(pulumi.URN)
			name := all[1].(string)

			assert.Equalf(t, name, "test-test-test1-exec-role", "unexpected role name on server %v", urn)
			wg.Done()
			return nil
		})

		wg.Wait()

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestLambdaCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newAwsRegistry(ctx, "test", "test", "eu-west-1")
		if err != nil {
			return err
		}

		res, err := r.DeployFunction(
			ctx,
			pulumi.NewFileArchive(""), //not needed for this test,
			"my-function",
			&schema.FunctionConfig{
				BaseConfig: schema.BaseConfig{
					Cloud:  "aws",
					Memory: 256,
				},
				Runtime: "go",
				Handler: "main",
				Timeout: 15,
			},
			nil,
		)

		if err != nil {
			return err
		}

		assert.Contains(t, res, "test-test-my-function")

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestFargateIAMRoleCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newAwsRegistry(ctx, "test", "test", "eu-west-1")
		if err != nil {
			return err
		}

		role, _, err := r.createFargateRoles(ctx, "test1")
		if err != nil {
			return err
		}

		assert.NotNil(t, role)
		wg := sync.WaitGroup{}
		wg.Add(1)

		pulumi.All(role.URN(), role.Name).ApplyT(func(all []interface{}) error {
			urn := all[0].(pulumi.URN)
			name := all[1].(string)

			assert.Equalf(t, name, "test-test-test1-exec-role", "unexpected role name on server %v", urn)
			wg.Done()
			return nil
		})

		wg.Wait()

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}

func TestInitCluster(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newAwsRegistry(ctx, "test", "test", "eu-west-1")
		if err != nil {
			return err
		}

		err = r.initCluster(ctx)
		if err != nil {
			return err
		}

		require.NotNil(t, r.cluster)

		wg := sync.WaitGroup{}
		wg.Add(1)

		pulumi.All(r.cluster.cluster.URN(), r.cluster.cluster.Name).ApplyT(func(all []interface{}) error {
			urn := all[0].(pulumi.URN)
			name := all[1].(string)

			assert.Equalf(t, name, "test-test-cluster", "unexpected cluster name on server %v", urn)
			wg.Done()
			return nil
		})

		wg.Add(1)

		pulumi.All(r.cluster.sg.URN(), r.cluster.sg.Name).ApplyT(func(all []interface{}) error {
			urn := all[0].(pulumi.URN)
			name := all[1].(string)

			assert.Equalf(t, name, "test-test-sg", "unexpected security group name on server %v", urn)
			wg.Done()
			return nil
		})

		wg.Add(1)

		pulumi.All(r.cluster.repo.URN(), r.cluster.repo.Name).ApplyT(func(all []interface{}) error {
			urn := all[0].(pulumi.URN)
			name := all[1].(string)

			assert.Equalf(t, name, "test-test-repo", "unexpected repo name on server %v", urn)
			wg.Done()
			return nil
		})

		wg.Wait()

		c := r.cluster

		// now that cluster is intiailised, once called again it should not attemp to create resources again
		err = r.initCluster(ctx)
		if err != nil {
			return err
		}

		assert.Equal(t, c, r.cluster)

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	require.NoError(t, err)
}
