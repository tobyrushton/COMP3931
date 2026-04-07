package registry

import (
	"sync"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
)

func TestIAMRoleCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newAwsRegistry(ctx, "test", "test")
		if err != nil {
			return err
		}

		role, err := r.createLambdaRole(ctx, "lambda-exec-role-test")
		if err != nil {
			return err
		}

		assert.NotNil(t, role)

		wg := sync.WaitGroup{}
		wg.Add(1)

		pulumi.All(role.URN(), role.Name).ApplyT(func(all []interface{}) error {
			urn := all[0].(pulumi.URN)
			name := all[1].(string)

			assert.Equalf(t, name, "lambda-exec-role-test", "unexpected role name on server %v", urn)
			wg.Done()
			return nil
		})

		wg.Wait()

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	assert.NoError(t, err)
}

func TestLambdaCreation(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		r, err := newAwsRegistry(ctx, "test", "test")
		if err != nil {
			return err
		}

		err = r.DeployFunction(
			ctx,
			pulumi.NewFileArchive(""), //not needed for this test,
			"my-function",
			"go",
			"./src",
		)

		if err != nil {
			return err
		}

		return nil
	}, pulumi.WithMocks("tests", "unit_tests", mockResourceMonitor(0)))

	assert.NoError(t, err)
}
