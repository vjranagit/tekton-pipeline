package catalog

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/vjranagit/tekton-pipeline/pkg/catalog"
)

// NewCatalogCmd creates the catalog command
func NewCatalogCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "catalog",
		Short: "Manage task catalog",
		Long:  "Browse, search, and manage the embedded Tekton task catalog",
	}

	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newSearchCmd())
	cmd.AddCommand(newShowCmd())

	return cmd
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all tasks in catalog",
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.NewLocalCatalog()
			if err != nil {
				return fmt.Errorf("failed to load catalog: %w", err)
			}

			tasks, err := cat.List()
			if err != nil {
				return fmt.Errorf("failed to list tasks: %w", err)
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "NAME\tVERSION\tCATEGORY\tDESCRIPTION")

			for _, task := range tasks {
				desc := task.Description
				if len(desc) > 50 {
					desc = desc[:47] + "..."
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
					task.Name, task.Version, task.Category, desc)
			}

			return w.Flush()
		},
	}
}

func newSearchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search QUERY",
		Short: "Search for tasks in catalog",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.NewLocalCatalog()
			if err != nil {
				return fmt.Errorf("failed to load catalog: %w", err)
			}

			tasks, err := cat.Search(args[0])
			if err != nil {
				return fmt.Errorf("failed to search tasks: %w", err)
			}

			if len(tasks) == 0 {
				fmt.Println("No tasks found matching:", args[0])
				return nil
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "NAME\tVERSION\tCATEGORY\tDESCRIPTION")

			for _, task := range tasks {
				desc := task.Description
				if len(desc) > 50 {
					desc = desc[:47] + "..."
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
					task.Name, task.Version, task.Category, desc)
			}

			return w.Flush()
		},
	}
}

func newShowCmd() *cobra.Command {
	var version string

	cmd := &cobra.Command{
		Use:   "show TASK_NAME",
		Short: "Show detailed information about a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.NewLocalCatalog()
			if err != nil {
				return fmt.Errorf("failed to load catalog: %w", err)
			}

			task, err := cat.Get(args[0], version)
			if err != nil {
				return fmt.Errorf("failed to get task: %w", err)
			}

			spec := task.Spec()
			fmt.Printf("Name: %s\n", spec.Metadata.Name)
			fmt.Printf("Version: %s\n", spec.Metadata.Labels["app.kubernetes.io/version"])
			fmt.Printf("Category: %s\n", spec.Metadata.Annotations["tekton.dev/categories"])
			fmt.Printf("Description: %s\n\n", spec.Spec.Description)

			if len(spec.Spec.Params) > 0 {
				fmt.Println("Parameters:")
				for _, param := range spec.Spec.Params {
					fmt.Printf("  - %s (%s): %s\n", param.Name, param.Type, param.Description)
					if param.Default != "" {
						fmt.Printf("    Default: %s\n", param.Default)
					}
				}
				fmt.Println()
			}

			if len(spec.Spec.Workspaces) > 0 {
				fmt.Println("Workspaces:")
				for _, ws := range spec.Spec.Workspaces {
					optional := ""
					if ws.Optional {
						optional = " (optional)"
					}
					fmt.Printf("  - %s%s: %s\n", ws.Name, optional, ws.Description)
				}
				fmt.Println()
			}

			if len(spec.Spec.Results) > 0 {
				fmt.Println("Results:")
				for _, result := range spec.Spec.Results {
					fmt.Printf("  - %s: %s\n", result.Name, result.Description)
				}
				fmt.Println()
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&version, "version", "v", "", "Task version (default: latest)")

	return cmd
}
