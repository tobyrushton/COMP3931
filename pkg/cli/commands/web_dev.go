//go:build !web

package commands

import (
	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
)

// this is so that we can build on test runners
// we don't really want to build + embed the ui for unit tests
func NewWebCmd(getApp func() *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "web",
		Short: "Start the web based UI for the workflow engine",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}

	return cmd
}
