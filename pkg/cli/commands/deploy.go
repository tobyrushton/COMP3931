package commands

import (
	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
)

func NewDeployCmd(getApp func() *app.App) *cobra.Command {
	var stackName string

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy a project to the cloud",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "", "Name of the stack to deploy")

	return cmd
}
