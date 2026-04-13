package commands

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
)

func NewDownCmd(getApp func() *app.App) *cobra.Command {
	var stackName string

	cmd := &cobra.Command{
		Use:   "down",
		Short: "Tear down a deployed project from the cloud",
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

			if err := d.Destroy(ctx); err != nil {
				return err
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")

	return cmd
}
