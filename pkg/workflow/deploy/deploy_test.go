package deploy

import (
	"context"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/tests/fakes"
)

var (
	boolTrue = true
)

type WorkflowDeployerTestSuite struct {
	suite.Suite

	ctx context.Context

	registry *fakes.FakeRegistry
	stack    *fakes.FakeIStack
}

func (s *WorkflowDeployerTestSuite) SetupTest() {
	s.registry = &fakes.FakeRegistry{}
	s.stack = &fakes.FakeIStack{}
	s.ctx = context.Background()

	s.stack.NameReturns("test")
}

func (s *WorkflowDeployerTestSuite) TestInitStackOnInitialisation() {
	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), s.stack.InitCallCount(), 1)
}

func (s *WorkflowDeployerTestSuite) TestErrNoStack() {
	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		nil,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)

	assert.Error(s.T(), err)
	assert.ErrorContains(s.T(), err, "stack cannot be nil")
}

func (s *WorkflowDeployerTestSuite) TestErrNoBundler() {
	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		nil,
		&fakes.FakeIPaths{},
		"test",
	)

	assert.Error(s.T(), err)
	assert.ErrorContains(s.T(), err, "bundler cannot be nil")
}

func (s *WorkflowDeployerTestSuite) TestErrNoRegistrar() {
	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		nil,
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)

	assert.Error(s.T(), err)
	assert.ErrorContains(s.T(), err, "registrar cannot be nil")
}

func (s *WorkflowDeployerTestSuite) TestErrNoPaths() {
	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		nil,
		"test",
	)

	assert.Error(s.T(), err)
	assert.ErrorContains(s.T(), err, "paths cannot be nil")
}

func (s *WorkflowDeployerTestSuite) TestErrPulumiDir() {
	p := &fakes.FakeIPaths{}
	p.PulumiReturns("", assert.AnError)

	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		p,
		"test",
	)

	assert.Error(s.T(), err)
	assert.ErrorIs(s.T(), err, assert.AnError)
}

func (s *WorkflowDeployerTestSuite) TestErrStackInit() {
	s.stack.InitReturns(assert.AnError)

	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)

	assert.Error(s.T(), err)
	assert.ErrorIs(s.T(), err, assert.AnError)
}

func TestErrNoRegistry(t *testing.T) {
	d, err := NewWorkflowDeployer(
		context.Background(),
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		&fakes.FakeIStack{},
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, assert.AnError
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)
	assert.NoError(t, err)

	_, err = d.getRegistries(nil, map[schema.CloudProvider][]schema.Task{
		"aws": {},
	})

	assert.Error(t, err)
	assert.ErrorIs(t, err, assert.AnError)
}

func (s *WorkflowDeployerTestSuite) TestCorrectInfraGenerated() {
	task1config := &schema.FunctionConfig{
		BaseConfig: schema.BaseConfig{
			Successors: &[]string{"task1"},
			Start:      &boolTrue,
			Cloud:      "aws",
		},
		Handler: "./task1",
		Runtime: "go",
	}

	task2config := &schema.FunctionConfig{
		BaseConfig: schema.BaseConfig{
			Successors: &[]string{"task2"},
			Cloud:      "aws",
		},
		Handler: "./task2",
		Runtime: "go",
	}

	task3config := &schema.ContainerConfig{
		BaseConfig: schema.BaseConfig{
			Cloud:  "aws",
			Memory: 512,
		},
		Context: "./task3",
		CPU:     "256",
	}

	_, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id: "test",
			Tasks: []schema.Task{
				{
					Id:     "task1",
					Type:   schema.TaskTypeFunction,
					Config: task1config,
				},
				{
					Id:     "task2",
					Type:   schema.TaskTypeFunction,
					Config: task2config,
				},
				{
					Id:     "task3",
					Config: task3config,
					Type:   schema.TaskTypeContainer,
				},
			},
			Config: schema.WorkflowConfig{
				Bucket: schema.CloudProviderAWS,
				Container: schema.WorkflowContainerConfig{
					CPU:    "1",
					Memory: 512,
					Cloud:  schema.CloudProviderAWS,
				},
			},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return s.registry, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)

	assert.NoError(s.T(), err)

	_, _, _, _, infraFunc := s.stack.InitArgsForCall(0)

	err = infraFunc(nil)

	assert.NoError(s.T(), err)

	assert.Equal(s.T(), s.registry.DeployFunctionCallCount(), 2)
	assert.Equal(s.T(), s.registry.DeployContainerCallCount(), 2)
	assert.Equal(s.T(), 1, s.registry.DeployBucketCallCount())

	_, _, id, cfg, _ := s.registry.DeployFunctionArgsForCall(0)
	assert.Equal(s.T(), "task1", id)
	assert.Equal(s.T(), task1config, cfg)

	_, _, id, cfg, _ = s.registry.DeployFunctionArgsForCall(1)
	assert.Equal(s.T(), "task2", id)
	assert.Equal(s.T(), task2config, cfg)

	_, id, cCfg, _ := s.registry.DeployContainerArgsForCall(0)
	assert.Equal(s.T(), "task3", id)
	assert.Equal(s.T(), task3config, cCfg)

	_, id, cCfg, _ = s.registry.DeployContainerArgsForCall(1)
	assert.Equal(s.T(), "engine", id)
	assert.Equal(s.T(), cCfg.Cloud, schema.CloudProviderAWS)
	assert.Equal(s.T(), cCfg.CPU, "1")
	assert.Equal(s.T(), cCfg.Memory, 512)

	_, bucketName := s.registry.DeployBucketArgsForCall(0)
	assert.Equal(s.T(), "workflow", bucketName)
}

func (s *WorkflowDeployerTestSuite) TestErrStackPath() {
	p := &fakes.FakeIPaths{}
	p.StackReturns("", assert.AnError)

	d, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		p,
		"test",
	)

	assert.NoError(s.T(), err)

	_, _, err = d.Deploy(s.ctx)
	assert.Error(s.T(), err)
	assert.ErrorIs(s.T(), err, assert.AnError)
}

func (s *WorkflowDeployerTestSuite) TestErrStackUp() {
	s.stack.UpReturns(auto.UpResult{}, assert.AnError)

	d, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:     "test",
			Tasks:  []schema.Task{},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return nil, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)

	assert.NoError(s.T(), err)

	_, _, err = d.Deploy(s.ctx)
	assert.Error(s.T(), err)
	assert.ErrorIs(s.T(), err, assert.AnError)
}

func (s *WorkflowDeployerTestSuite) TestErrGetCreds() {
	s.registry.GetCredentialsReturns(nil, assert.AnError)

	d, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id: "test",
			Tasks: []schema.Task{
				{
					Id:   "task1",
					Type: schema.TaskTypeFunction,
					Config: &schema.FunctionConfig{
						BaseConfig: schema.BaseConfig{
							Cloud: schema.CloudProviderAWS,
						},
					},
				},
			},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return s.registry, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)

	assert.NoError(s.T(), err)

	err = d.deployInfra()(nil)
	assert.Error(s.T(), err)
	assert.ErrorIs(s.T(), err, assert.AnError)
}

func (s *WorkflowDeployerTestSuite) TestMissingTaskOutput() {
	d, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id: "test",
			Tasks: []schema.Task{
				{
					Id:   "task1",
					Type: schema.TaskTypeFunction,
					Config: &schema.FunctionConfig{
						BaseConfig: schema.BaseConfig{
							Cloud: schema.CloudProviderAWS,
						},
					},
				},
			},
			Config: schema.WorkflowConfig{},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return s.registry, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)
	assert.NoError(s.T(), err)

	s.stack.UpReturns(auto.UpResult{}, nil)

	_, _, err = d.Deploy(s.ctx)
	assert.Error(s.T(), err)
	assert.ErrorContains(s.T(), err, "task task1 has no outputs")
}

func (s *WorkflowDeployerTestSuite) TestMissingBucketOutput() {
	d, err := NewWorkflowDeployer(
		s.ctx,
		schema.Workflow{
			Id:    "test",
			Tasks: []schema.Task{},
			Config: schema.WorkflowConfig{
				Bucket: "aws",
				Region: map[schema.CloudProvider]string{
					schema.CloudProviderAWS: "eu-west-2",
				},
			},
		},
		s.stack,
		func(ctx *pulumi.Context, provider schema.CloudProvider, id, stack, region string) (registry.Registry, error) {
			return s.registry, nil
		},
		func(s1, s2, s3 string, cloudProvider schema.CloudProvider) (string, error) { return "", nil },
		&fakes.FakeIPaths{},
		"test",
	)
	assert.NoError(s.T(), err)

	s.stack.UpReturns(auto.UpResult{}, nil)

	_, _, err = d.Deploy(s.ctx)
	assert.Error(s.T(), err)
	assert.ErrorContains(s.T(), err, "bucket name not found in output map")
}

func TestWorkflowDepoyerTestSuite(t *testing.T) {
	suite.Run(t, new(WorkflowDeployerTestSuite))
}
