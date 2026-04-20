package commands

import (
	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
)

func NewRunCmd(getApp func() *app.App) *cobra.Command {
	var stackName string

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Start the run process for the task",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")

	return cmd
}
