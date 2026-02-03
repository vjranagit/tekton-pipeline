package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/vjranagit/tekton-pipeline/cmd/tknctl/analytics"
	"github.com/vjranagit/tekton-pipeline/cmd/tknctl/cache"
	"github.com/vjranagit/tekton-pipeline/cmd/tknctl/catalog"
	"github.com/vjranagit/tekton-pipeline/cmd/tknctl/pipeline"
	"github.com/vjranagit/tekton-pipeline/cmd/tknctl/task"
	"github.com/vjranagit/tekton-pipeline/cmd/tknctl/templates"
)

var (
	version = "0.2.0"
	commit  = "dev"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "tknctl",
		Short: "Tekton Pipeline Toolkit - Local CI/CD pipeline development tool",
		Long: `tknctl is a local-first Tekton pipeline development toolkit.

It provides task catalog management, pipeline building, local execution
capabilities, result caching, performance analytics, and pipeline templates
without requiring a Kubernetes cluster for development.`,
		Version: fmt.Sprintf("%s (%s)", version, commit),
	}

	// Add subcommands
	rootCmd.AddCommand(catalog.NewCatalogCmd())
	rootCmd.AddCommand(task.NewTaskCmd())
	rootCmd.AddCommand(pipeline.NewPipelineCmd())
	rootCmd.AddCommand(cache.NewCacheCmd())
	rootCmd.AddCommand(analytics.NewAnalyticsCmd())
	rootCmd.AddCommand(templates.NewTemplatesCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
