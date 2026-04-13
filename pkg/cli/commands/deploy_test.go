package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
)

func TestDeployCmdNoApp(t *testing.T) {
	cmd := NewDeployCmd(func() *app.App {
		return nil
	})

	err := cmd.RunE(cmd, []string{})
	assert.Error(t, err)
}

func TestDeployCmdInvalidApp(t *testing.T) {
	cmd := NewDeployCmd(func() *app.App {
		return &app.App{}
	})

	err := cmd.RunE(cmd, []string{})
	assert.Error(t, err)
}
