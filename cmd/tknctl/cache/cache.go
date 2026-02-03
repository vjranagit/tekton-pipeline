package cache

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vjranagit/tekton-pipeline/pkg/cache"
)

// NewCacheCmd creates the cache command
func NewCacheCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cache",
		Short: "Manage task result cache",
		Long:  `Manage cached task results to speed up pipeline executions`,
	}

	cmd.AddCommand(newCacheStatsCmd())
	cmd.AddCommand(newCacheClearCmd())

	return cmd
}

func newCacheStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Display cache statistics",
		Long:  `Show statistics about cached task results`,
		RunE: func(cmd *cobra.Command, args []string) error {
			taskCache, err := cache.NewTaskCache("")
			if err != nil {
				return fmt.Errorf("failed to initialize cache: %w", err)
			}

			stats, err := taskCache.Stats()
			if err != nil {
				return fmt.Errorf("failed to get stats: %w", err)
			}

			fmt.Println("📦 Cache Statistics")
			fmt.Println()
			fmt.Printf("Total Entries: %d\n", stats.TotalEntries)
			fmt.Printf("Total Size: %s\n", stats.FormatSize())
			
			if !stats.OldestEntry.IsZero() {
				fmt.Printf("Oldest Entry: %s\n", stats.OldestEntry.Format("2006-01-02 15:04:05"))
			}
			if !stats.NewestEntry.IsZero() {
				fmt.Printf("Newest Entry: %s\n", stats.NewestEntry.Format("2006-01-02 15:04:05"))
			}

			if len(stats.ByTask) > 0 {
				fmt.Println("\nEntries by Task:")
				for taskName, count := range stats.ByTask {
					fmt.Printf("  %s: %d\n", taskName, count)
				}
			}

			return nil
		},
	}
}

func newCacheClearCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "clear",
		Short: "Clear all cached results",
		Long:  `Remove all cached task results`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !force {
				fmt.Print("Are you sure you want to clear the cache? (y/N): ")
				var response string
				fmt.Scanln(&response)
				if response != "y" && response != "Y" {
					fmt.Println("Cancelled")
					return nil
				}
			}

			taskCache, err := cache.NewTaskCache("")
			if err != nil {
				return fmt.Errorf("failed to initialize cache: %w", err)
			}

			if err := taskCache.Clear(); err != nil {
				return fmt.Errorf("failed to clear cache: %w", err)
			}

			fmt.Println("✓ Cache cleared successfully")
			return nil
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation prompt")

	return cmd
}
