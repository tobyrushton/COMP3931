package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/bundler"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
	"github.com/tobyrushton/COMP3931/pkg/cli/commands"
	"github.com/tobyrushton/COMP3931/pkg/paths"
	"github.com/tobyrushton/COMP3931/pkg/registry"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/stack"
)

var a *app.App

func NewRootCmd() *cobra.Command {

	getApp := func() *app.App {
		return a
	}

	root := &cobra.Command{
		Use:               "workflow",
		Short:             "A CLI for managing workflows",
		PersistentPreRunE: setUpApp,
	}

	root.AddCommand(commands.NewDeployCmd(getApp))
	root.AddCommand(commands.NewDownCmd(getApp))
	root.AddCommand(commands.NewRunCmd(getApp))
	root.AddCommand(commands.NewRemoveCmd(getApp))
	root.AddCommand(commands.NewCancelCmd(getApp))
	root.AddCommand(commands.NewRefreshCmd(getApp))
	root.AddCommand(commands.NewWebCmd(getApp))

	return root
}

func getSchema(path string) (schema.Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return schema.Workflow{}, err
	}

	s, err := schema.NewSchema(data)
	if err != nil {
		return schema.Workflow{}, err
	}

	return *s, nil
}

func setUpApp(cmd *cobra.Command, args []string) error {
	paths, err := paths.New()
	if err != nil {
		return err
	}

	cfgPath, err := paths.Config()
	if err != nil {
		return err
	}

	schema, err := getSchema(cfgPath)
	if err != nil {
		return err
	}

	stack := stack.NewStack()

	a, err = app.NewApp(
		schema,
		paths,
		registry.NewRegistry,
		bundler.Bundle,
		stack,
	)
	if err != nil {
		return err
	}

	return nil
}
