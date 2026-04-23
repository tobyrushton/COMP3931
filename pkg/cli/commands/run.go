package commands

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
	"github.com/tobyrushton/COMP3931/pkg/schema"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

func NewRunCmd(getApp func() *app.App) *cobra.Command {
	var stackName string

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Start the run process for the task",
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

			outputs, err := stack.GetOutputs(ctx)
			if err != nil {
				return err
			}

			wf := a.GetWorkflow()

			tsk := task.Task{
				Id:      "engine",
				Cloud:   wf.Config.Container.Cloud,
				Type:    schema.TaskTypeContainer,
				Outputs: make(map[string]any),
			}

			for k, v := range outputs {
				if strings.Contains(k, "engine") {
					tsk.Outputs[k] = v.Value
				}
			}

			runner, err := a.GetContainerRunner(&tsk, wf.Id, stackName)
			if err != nil {
				return err
			}

			if err := runner.Start(ctx); err != nil {
				return err
			}
			fmt.Println("Workflow started successfully")

			return nil
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")

	return cmd
}
