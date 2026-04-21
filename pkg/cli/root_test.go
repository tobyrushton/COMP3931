package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetupApp(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	cwd, err := os.Getwd()
	assert.NoError(t, err)

	os.Args = []string{filepath.Join(cwd, "testdata", "valid", "workflow.exe")}

	err = setUpApp(nil, []string{})
	assert.NoError(t, err)
}

func TestSetupAppInvalidWorkflow(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	cwd, err := os.Getwd()
	assert.NoError(t, err)

	os.Args = []string{filepath.Join(cwd, "testdata", "invalid", "workflow.exe")}

	err = setUpApp(nil, []string{})
	assert.Error(t, err)
}

func TestSetupAppNoWorkflow(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	os.Args = []string{filepath.Join("nonexistent", "workflow.exe")}

	err := setUpApp(nil, []string{})
	assert.Error(t, err)
}

func TestRootCmd(t *testing.T) {
	cmd := NewRootCmd()
	assert.NotNil(t, cmd)

	assert.Equal(t, 6, len(cmd.Commands()))
}
