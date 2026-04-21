package commands

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
)

func NewRefreshCmd(getApp func() *app.App) *cobra.Command {
	var stackName string

	cmd := &cobra.Command{
		Use:   "refresh",
		Short: "Refresh the stack deployment",
		RunE: func(cmd *cobra.Command, args []string) error {
			a := getApp()
			if a == nil {
				return errors.New("no app found")
			}

			ctx := cmd.Context()

			stack, err := a.GetStack(ctx, stackName)
			if err != nil {
				return err
			}

			if _, err := stack.Refresh(ctx); err != nil {
				return err
			}
			fmt.Println("Stack deployment refreshed successfully")

			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")

	return cmd
}
