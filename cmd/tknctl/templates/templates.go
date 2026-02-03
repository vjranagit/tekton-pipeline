package templates

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vjranagit/tekton-pipeline/pkg/templates"
	"gopkg.in/yaml.v3"
)

// NewTemplatesCmd creates the templates command
func NewTemplatesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "templates",
		Aliases: []string{"tmpl", "template"},
		Short:   "Manage pipeline templates",
		Long:    `Browse, search, and use pre-built pipeline templates`,
	}

	cmd.AddCommand(newTemplatesListCmd())
	cmd.AddCommand(newTemplatesShowCmd())
	cmd.AddCommand(newTemplatesSearchCmd())
	cmd.AddCommand(newTemplatesUseCmd())

	return cmd
}

func newTemplatesListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all available templates",
		Long:  `Display all pipeline templates in the library`,
		RunE: func(cmd *cobra.Command, args []string) error {
			lib, err := templates.NewTemplateLibrary()
			if err != nil {
				return fmt.Errorf("failed to load templates: %w", err)
			}

			allTemplates := lib.List()
			if len(allTemplates) == 0 {
				fmt.Println("No templates available")
				return nil
			}

			fmt.Println("📋 Available Pipeline Templates")
			fmt.Println()

			// Group by category
			byCategory := make(map[string][]templates.Template)
			for _, tmpl := range allTemplates {
				byCategory[tmpl.Category] = append(byCategory[tmpl.Category], tmpl)
			}

			for category, tmpls := range byCategory {
				fmt.Printf("## %s\n", category)
				for _, tmpl := range tmpls {
					fmt.Printf("  • %-25s %s\n", tmpl.Name, tmpl.Description)
					if len(tmpl.Tags) > 0 {
						fmt.Printf("    Tags: %s\n", strings.Join(tmpl.Tags, ", "))
					}
				}
				fmt.Println()
			}

			fmt.Printf("Total: %d templates\n", len(allTemplates))
			fmt.Println("\nUse 'tknctl templates show <name>' for details")

			return nil
		},
	}
}

func newTemplatesShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <template-name>",
		Short: "Show template details",
		Long:  `Display detailed information about a specific template`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lib, err := templates.NewTemplateLibrary()
			if err != nil {
				return fmt.Errorf("failed to load templates: %w", err)
			}

			tmpl, err := lib.Get(args[0])
			if err != nil {
				return err
			}

			fmt.Printf("📄 Template: %s\n", tmpl.Name)
			fmt.Println("═══════════════════════════════════════════")
			fmt.Printf("Category:    %s\n", tmpl.Category)
			fmt.Printf("Description: %s\n", tmpl.Description)
			
			if len(tmpl.Tags) > 0 {
				fmt.Printf("Tags:        %s\n", strings.Join(tmpl.Tags, ", "))
			}
			
			fmt.Println()
			fmt.Println("Variables:")
			for _, v := range tmpl.Variables {
				required := ""
				if v.Required {
					required = " (required)"
				}
				defaultVal := ""
				if v.Default != "" {
					defaultVal = fmt.Sprintf(" [default: %s]", v.Default)
				}
				fmt.Printf("  • %-20s %s%s%s\n", v.Name, v.Description, required, defaultVal)
			}

			fmt.Println()
			fmt.Println("Pipeline Tasks:")
			for i, task := range tmpl.Pipeline.Spec.Tasks {
				fmt.Printf("  %d. %s (%s)\n", i+1, task.Name, task.TaskRef.Name)
				if len(task.RunAfter) > 0 {
					fmt.Printf("     Depends on: %s\n", strings.Join(task.RunAfter, ", "))
				}
			}

			fmt.Println()
			fmt.Printf("Usage: tknctl templates use %s --var repo-url=<url> ...\n", tmpl.Name)

			return nil
		},
	}
}

func newTemplatesSearchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search for templates",
		Long:  `Search templates by name, description, tags, or category`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lib, err := templates.NewTemplateLibrary()
			if err != nil {
				return fmt.Errorf("failed to load templates: %w", err)
			}

			results := lib.Search(args[0])
			if len(results) == 0 {
				fmt.Printf("No templates found matching '%s'\n", args[0])
				return nil
			}

			fmt.Printf("🔍 Search results for '%s':\n\n", args[0])
			for _, tmpl := range results {
				fmt.Printf("• %-25s %s\n", tmpl.Name, tmpl.Description)
				fmt.Printf("  Category: %s | Tags: %s\n", tmpl.Category, strings.Join(tmpl.Tags, ", "))
				fmt.Println()
			}

			fmt.Printf("Found %d template(s)\n", len(results))

			return nil
		},
	}
}

func newTemplatesUseCmd() *cobra.Command {
	var variables []string
	var output string

	cmd := &cobra.Command{
		Use:   "use <template-name>",
		Short: "Generate pipeline from template",
		Long:  `Create a pipeline from a template with variable substitution`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lib, err := templates.NewTemplateLibrary()
			if err != nil {
				return fmt.Errorf("failed to load templates: %w", err)
			}

			// Parse variables
			varMap := make(map[string]string)
			for _, v := range variables {
				parts := strings.SplitN(v, "=", 2)
				if len(parts) != 2 {
					return fmt.Errorf("invalid variable format: %s (expected key=value)", v)
				}
				varMap[parts[0]] = parts[1]
			}

			pipeline, err := lib.Instantiate(args[0], varMap)
			if err != nil {
				return err
			}

			// Generate YAML
			data, err := yaml.Marshal(pipeline)
			if err != nil {
				return fmt.Errorf("failed to generate YAML: %w", err)
			}

			if output == "" {
				// Print to stdout
				fmt.Println(string(data))
			} else {
				// Write to file
				if err := os.WriteFile(output, data, 0644); err != nil {
					return fmt.Errorf("failed to write file: %w", err)
				}
				fmt.Printf("✓ Pipeline written to %s\n", output)
			}

			return nil
		},
	}

	cmd.Flags().StringArrayVarP(&variables, "var", "v", []string{}, "Template variables (key=value)")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (stdout if not specified)")

	return cmd
}
