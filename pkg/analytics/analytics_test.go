package analytics

import (
	"os"
	"testing"
	"time"

	"github.com/vjranagit/tekton-pipeline/pkg/types"
)

func TestAnalytics(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "tknctl-analytics-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	analytics, err := NewAnalytics(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create analytics: %v", err)
	}

	// Record some test executions
	now := time.Now()
	
	records := []ExecutionRecord{
		{
			Type:      "task",
			Name:      "git-clone",
			Status:    types.StatusSucceeded,
			StartTime: now.Add(-10 * time.Minute),
			EndTime:   now.Add(-9 * time.Minute),
			Duration:  1 * time.Minute,
			CacheHit:  false,
		},
		{
			Type:      "task",
			Name:      "git-clone",
			Status:    types.StatusSucceeded,
			StartTime: now.Add(-8 * time.Minute),
			EndTime:   now.Add(-7 * time.Minute),
			Duration:  1 * time.Minute,
			CacheHit:  true,
		},
		{
			Type:      "task",
			Name:      "buildah",
			Status:    types.StatusSucceeded,
			StartTime: now.Add(-6 * time.Minute),
			EndTime:   now.Add(-3 * time.Minute),
			Duration:  3 * time.Minute,
			CacheHit:  false,
		},
		{
			Type:      "task",
			Name:      "pytest",
			Status:    types.StatusFailed,
			StartTime: now.Add(-2 * time.Minute),
			EndTime:   now.Add(-1 * time.Minute),
			Duration:  1 * time.Minute,
			CacheHit:  false,
		},
	}

	for _, record := range records {
		if err := analytics.Record(record); err != nil {
			t.Fatalf("Failed to record: %v", err)
		}
	}

	// Compute stats
	stats, err := analytics.ComputeStats(7)
	if err != nil {
		t.Fatalf("Failed to compute stats: %v", err)
	}

	if stats.TotalExecutions != 4 {
		t.Errorf("Expected 4 executions, got %d", stats.TotalExecutions)
	}

	expectedSuccess := 75.0 // 3 out of 4 succeeded
	if stats.SuccessRate != expectedSuccess {
		t.Errorf("Expected success rate %.1f%%, got %.1f%%", expectedSuccess, stats.SuccessRate)
	}

	expectedCacheHit := 25.0 // 1 out of 4 cache hit
	if stats.CacheHitRate != expectedCacheHit {
		t.Errorf("Expected cache hit rate %.1f%%, got %.1f%%", expectedCacheHit, stats.CacheHitRate)
	}

	// Check task stats
	gitCloneStats := stats.ByTask["git-clone"]
	if gitCloneStats.ExecutionCount != 2 {
		t.Errorf("Expected 2 git-clone executions, got %d", gitCloneStats.ExecutionCount)
	}

	if gitCloneStats.CacheHitCount != 1 {
		t.Errorf("Expected 1 cache hit for git-clone, got %d", gitCloneStats.CacheHitCount)
	}

	// Check slowest tasks
	if len(stats.SlowestTasks) == 0 {
		t.Error("Expected slowest tasks, got none")
	}

	if stats.SlowestTasks[0].TaskName != "buildah" {
		t.Errorf("Expected slowest task 'buildah', got '%s'", stats.SlowestTasks[0].TaskName)
	}
}
