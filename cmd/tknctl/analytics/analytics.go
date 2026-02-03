package analytics

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vjranagit/tekton-pipeline/pkg/analytics"
)

// NewAnalyticsCmd creates the analytics command
func NewAnalyticsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "analytics",
		Short: "View execution analytics and performance metrics",
		Long:  `Analyze task and pipeline execution history to identify bottlenecks and trends`,
	}

	cmd.AddCommand(newAnalyticsStatsCmd())
	cmd.AddCommand(newAnalyticsDashboardCmd())

	return cmd
}

func newAnalyticsStatsCmd() *cobra.Command {
	var days int

	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show execution statistics",
		Long:  `Display aggregated execution statistics for tasks and pipelines`,
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := analytics.NewAnalytics("")
			if err != nil {
				return fmt.Errorf("failed to initialize analytics: %w", err)
			}

			stats, err := a.ComputeStats(days)
			if err != nil {
				return fmt.Errorf("failed to compute stats: %w", err)
			}

			fmt.Print(stats.FormatStats())
			return nil
		},
	}

	cmd.Flags().IntVarP(&days, "days", "d", 7, "Number of days to analyze")

	return cmd
}

func newAnalyticsDashboardCmd() *cobra.Command {
	var days int

	cmd := &cobra.Command{
		Use:   "dashboard",
		Short: "Show interactive analytics dashboard",
		Long:  `Display a detailed dashboard with execution trends and insights`,
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := analytics.NewAnalytics("")
			if err != nil {
				return fmt.Errorf("failed to initialize analytics: %w", err)
			}

			stats, err := a.ComputeStats(days)
			if err != nil {
				return fmt.Errorf("failed to compute stats: %w", err)
			}

			// Enhanced dashboard output
			fmt.Println("╔════════════════════════════════════════════╗")
			fmt.Println("║     Tekton Pipeline Analytics Dashboard    ║")
			fmt.Println("╚════════════════════════════════════════════╝")
			fmt.Println()

			fmt.Printf("📊 Overview (Last %d days)\n", days)
			fmt.Println("─────────────────────────────────────────────")
			fmt.Printf("Total Executions:  %d\n", stats.TotalExecutions)
			fmt.Printf("Success Rate:      %.1f%%\n", stats.SuccessRate)
			fmt.Printf("Cache Hit Rate:    %.1f%%\n", stats.CacheHitRate)
			fmt.Println()

			if len(stats.SlowestTasks) > 0 {
				fmt.Println("🐌 Performance Bottlenecks")
				fmt.Println("─────────────────────────────────────────────")
				for i, task := range stats.SlowestTasks {
					fmt.Printf("%d. %-20s %.2fs avg (%.2fs - %.2fs)\n",
						i+1,
						task.TaskName,
						task.AverageDuration.Seconds(),
						task.MinDuration.Seconds(),
						task.MaxDuration.Seconds())
				}
				fmt.Println()
			}

			if len(stats.ByTask) > 0 {
				fmt.Println("📈 Task Breakdown")
				fmt.Println("─────────────────────────────────────────────")
				for taskName, task := range stats.ByTask {
					successRate := 0.0
					if task.ExecutionCount > 0 {
						successRate = float64(task.SuccessCount) / float64(task.ExecutionCount) * 100
					}
					cacheRate := 0.0
					if task.ExecutionCount > 0 {
						cacheRate = float64(task.CacheHitCount) / float64(task.ExecutionCount) * 100
					}
					
					fmt.Printf("%-20s | Runs: %3d | Success: %5.1f%% | Cache: %5.1f%% | Avg: %.2fs\n",
						taskName,
						task.ExecutionCount,
						successRate,
						cacheRate,
						task.AverageDuration.Seconds())
				}
				fmt.Println()
			}

			fmt.Println("💡 Recommendations")
			fmt.Println("─────────────────────────────────────────────")
			
			// Generate recommendations
			if stats.CacheHitRate < 30 {
				fmt.Println("• Consider enabling caching for frequently executed tasks")
			}
			
			if stats.SuccessRate < 90 {
				fmt.Println("• Investigate failing tasks to improve pipeline reliability")
			}

			for _, task := range stats.SlowestTasks {
				if task.AverageDuration.Seconds() > 60 {
					fmt.Printf("• Task '%s' is slow (%.0fs avg) - consider optimization\n",
						task.TaskName, task.AverageDuration.Seconds())
				}
			}

			if len(stats.SlowestTasks) == 0 && stats.SuccessRate >= 90 && stats.CacheHitRate >= 30 {
				fmt.Println("• Your pipelines are running smoothly! ✨")
			}

			return nil
		},
	}

	cmd.Flags().IntVarP(&days, "days", "d", 7, "Number of days to analyze")

	return cmd
}
