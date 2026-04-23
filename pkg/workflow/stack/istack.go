package stack

import (
	"context"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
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
	) error
	Up(ctx context.Context, opts ...optup.Option) (auto.UpResult, error)
	Destroy(ctx context.Context, opts ...optdestroy.Option) (auto.DestroyResult, error)
	Name() string
	GetOutputs(ctx context.Context) (auto.OutputMap, error)
	RemoveStack(ctx context.Context) error
	Cancel(ctx context.Context) error
	Refresh(ctx context.Context) (auto.RefreshResult, error)
}
