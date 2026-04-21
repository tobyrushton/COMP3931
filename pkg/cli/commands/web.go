package commands

import (
	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
)

func NewWebCmd(getApp func() *app.App) *cobra.Command {
	var stackName string

	cmd := &cobra.Command{
		Use:   "web",
		Short: "Start the web based UI for the workflow engine",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")
	return cmd
}
