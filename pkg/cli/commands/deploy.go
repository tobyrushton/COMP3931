package commands

import (
	"errors"
	"fmt"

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
			if a == nil {
				return errors.New("no app found")
			}

			ctx := cmd.Context()

			d, err := a.NewWorkflowDeployer(ctx, stackName)
			if err != nil {
				return err
			}

			if _, _, err := d.Deploy(ctx); err != nil {
				return err
			}
			fmt.Println("Workflow deployed successfully")

			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")

	return cmd
}
