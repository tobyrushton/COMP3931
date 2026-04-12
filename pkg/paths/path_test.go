package paths

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetRoot(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)

	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()
	os.Args = []string{filepath.Join(cwd, "testdata", "test.exe")}

	p, err := New()
	if err != nil {
		require.NoError(t, err)
	}

	root := p.Root()
	assert.Equal(t, filepath.Join(cwd, "testdata"), root)
}

func TestGetConfig(t *testing.T) {
	p, err := New()
	require.NoError(t, err)

	// here we need to overwrite the root path for testing only.
	p.root = "./testdata"

	config, err := p.Config()
	require.NoError(t, err)
	require.NotEmpty(t, config)
}

func TestGetConfigDoesNotExist(t *testing.T) {
	p, err := New()
	require.NoError(t, err)

	// here we need to overwrite the root path for testing only.
	p.root = "./testdata/no-config"

	_, err = p.Config()
	require.Error(t, err)
}

func TestGetPulumi(t *testing.T) {
	p, err := New()
	require.NoError(t, err)

	// here we need to overwrite the root path for testing only.
	p.root = "./testdata"

	// check it can get the pulumi path and that it creates the directory if it doesn't exist.
	path, err := p.Pulumi()
	require.NoError(t, err)
	require.Equal(t, "testdata/.workflow/pulumi", path)

	// check it can get the pulumi path again and that it doesn't error if the directory already exists.
	path, err = p.Pulumi()
	require.NoError(t, err)
	require.Equal(t, "testdata/.workflow/pulumi", path)

	err = os.RemoveAll(p.root + "/.workflow")
	require.NoError(t, err)
}

func TestGetStack(t *testing.T) {
	p, err := New()
	require.NoError(t, err)

	// here we need to overwrite the root path for testing only.
	p.root = "./testdata"

	// check it can get the stack path and that it creates the directory if it doesn't exist.
	path, err := p.Stack("test-stack")
	require.NoError(t, err)
	require.Equal(t, "testdata/.workflow/test-stack", path)

	// check it can get the stack path again and that it doesn't error if the directory already exists.
	path, err = p.Stack("test-stack")
	require.NoError(t, err)
	require.Equal(t, "testdata/.workflow/test-stack", path)

	err = os.RemoveAll(p.root + "/.workflow")
	require.NoError(t, err)
}

func TestGetStackWithInvalidName(t *testing.T) {
	p, err := New()
	require.NoError(t, err)

	// here we need to overwrite the root path for testing only.
	p.root = "./testdata"

	// check it returns an error if the stack name is invalid.
	_, err = p.Stack("")
	require.Error(t, err)

	_, err = p.Stack("invalid/stack")
	require.Error(t, err)
}

func TestRemoveStack(t *testing.T) {
	p, err := New()
	require.NoError(t, err)

	// here we need to overwrite the root path for testing only.
	p.root = "./testdata"

	// check it can remove the stack directory if it exists.
	os.MkdirAll(p.root+"/.workflow/test-stack", os.ModePerm)
	err = p.RemoveStack("test-stack")
	require.NoError(t, err)

	_, err = os.Stat(p.root + "/.workflow/test-stack")
	require.True(t, os.IsNotExist(err))

	// check no error for stack that doesn't exist.
	err = p.RemoveStack("non-existent-stack")
	require.NoError(t, err)

	// check invalid names
	err = p.RemoveStack("invalid/stack")
	require.Error(t, err)

	err = p.RemoveStack("")
	require.Error(t, err)
}
