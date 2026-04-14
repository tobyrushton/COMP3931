package stack

import (
	"context"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../../tests/fakes/istack.go . IStack
type IStack interface {
	Init(
		ctx context.Context,
		stackName,
		projectName,
		statePath string,
		deployFunc func(*pulumi.Context) error,
		wf *schema.Workflow,
	) error
	Up(ctx context.Context, opts ...optup.Option) (auto.UpResult, error)
	Destroy(ctx context.Context, opts ...optdestroy.Option) (auto.DestroyResult, error)
	Name() string
}
