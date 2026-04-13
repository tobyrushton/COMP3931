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
			a := getApp()

			ctx := cmd.Context()

			d, err := a.NewWorkflowDeployer(ctx, stackName)
			if err != nil {
				return err
			}

			if _, err := d.Deploy(ctx); err != nil {
				return err
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")

	return cmd
}
