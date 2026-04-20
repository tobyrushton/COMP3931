package stack

import (
	"context"
	"errors"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Stack struct {
	inner *auto.Stack
}

func NewStack() *Stack {
	return &Stack{}
}

func (s *Stack) Init(
	ctx context.Context,
	stackName, projectName, statePath string,
	deployFunc func(*pulumi.Context) error,
) error {
	stack, err := auto.UpsertStackInlineSource(ctx, stackName, projectName, deployFunc,
		auto.EnvVars(map[string]string{
			"PULUMI_BACKEND_URL":       "file://" + statePath,
			"PULUMI_CONFIG_PASSPHRASE": "tmp",
		}),
	)
	if err != nil {
		return err
	}

	s.inner = &stack
	return nil
}

func (s *Stack) Up(ctx context.Context, opts ...optup.Option) (auto.UpResult, error) {
	if s.inner == nil {
		return auto.UpResult{}, errors.New("stack must be initialised")
	}
	return s.inner.Up(ctx, opts...)
}

func (s *Stack) Destroy(ctx context.Context, opts ...optdestroy.Option) (auto.DestroyResult, error) {
	if s.inner == nil {
		return auto.DestroyResult{}, errors.New("stack must be initialised")
	}
	return s.inner.Destroy(ctx, opts...)
}

func (s *Stack) RemoveStack(ctx context.Context) error {
	if s.inner == nil {
		return errors.New("stack must be initialised")
	}
	return s.inner.Workspace().RemoveStack(ctx, s.inner.Name())
}

func (s *Stack) Name() string {
	if s.inner == nil {
		return ""
	}
	return s.inner.Name()
}

func (s *Stack) Refresh(ctx context.Context) (auto.RefreshResult, error) {
	if s.inner == nil {
		return auto.RefreshResult{}, errors.New("stack must be initialised")
	}
	return s.inner.Refresh(ctx)
}

func (s *Stack) Cancel(ctx context.Context) error {
	if s.inner == nil {
		return errors.New("stack must be initialised")
	}
	return s.inner.Cancel(ctx)
}

func (s *Stack) GetOutputs(ctx context.Context) (auto.OutputMap, error) {
	if s.inner == nil {
		return nil, errors.New("stack must be initialised")
	}
	outputs, err := s.inner.Outputs(ctx)
	if err != nil {
		return nil, err
	}
	return outputs, nil
}
