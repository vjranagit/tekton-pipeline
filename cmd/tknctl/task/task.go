package task

import (
	"github.com/spf13/cobra"
)

// NewTaskCmd creates the task command
func NewTaskCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Manage tasks",
		Long:  "Create, validate, and export Tekton tasks",
	}

	cmd.AddCommand(newValidateCmd())
	cmd.AddCommand(newExportCmd())

	return cmd
}

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate FILE",
		Short: "Validate a task definition",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: Implement task validation
			cmd.Println("Task validation not yet implemented")
			return nil
		},
	}
}

func newExportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "export TASK_NAME",
		Short: "Export a catalog task to YAML",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: Implement task export
			cmd.Println("Task export not yet implemented")
			return nil
		},
	}
}
