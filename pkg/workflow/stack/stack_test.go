package stack

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
)

func TestStackInit(t *testing.T) {
	s := NewStack()
	err := s.Init(
		t.Context(),
		"test-stack",
		"test-project",
		"./testdata/test-state",
		func(ctx *pulumi.Context) error {
			return nil
		},
	)
	// file does not exist, so should error
	assert.Error(t, err)

	os.MkdirAll("./testdata/test-state", os.ModePerm)
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	err = s.Init(
		t.Context(),
		"test-stack",
		"test-project",
		filepath.Join(cwd, "testdata", "test-state"),
		func(ctx *pulumi.Context) error {
			ctx.Export("foo", pulumi.String("bar"))
			return nil
		},
	)
	assert.NoError(t, err)

	os.RemoveAll("./testdata/test-state")
}

func TestStackUp(t *testing.T) {
	s := NewStack()

	// we're actually only testing that Init() has been called
	_, err := s.Up(t.Context())
	assert.Error(t, err)
}

func TestStackDestroy(t *testing.T) {
	s := NewStack()

	// we're actually only testing that Init() has been called
	_, err := s.Destroy(t.Context())
	assert.Error(t, err)
}

func TestStackRemoveStack(t *testing.T) {
	s := NewStack()

	// we're actually only testing that Init() has been called
	err := s.RemoveStack(t.Context())
	assert.Error(t, err)
}

func TestStackName(t *testing.T) {
	s := NewStack()
	assert.Equal(t, "", s.Name())
}

func TestStackRefresh(t *testing.T) {
	s := NewStack()

	// we're actually only testing that Init() has been called
	_, err := s.Refresh(t.Context())
	assert.Error(t, err)
}

func TestStackGetOutputs(t *testing.T) {
	s := NewStack()

	// we're actually only testing that Init() has been called
	_, err := s.GetOutputs(t.Context())
	assert.Error(t, err)
}
