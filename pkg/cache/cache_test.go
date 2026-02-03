package cache

import (
	"os"
	"testing"
	"time"

	"github.com/vjranagit/tekton-pipeline/pkg/types"
)

func TestTaskCache(t *testing.T) {
	// Create temporary cache directory
	tmpDir, err := os.MkdirTemp("", "tknctl-cache-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	cache, err := NewTaskCache(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create cache: %v", err)
	}

	// Test cache miss
	params := map[string]string{"url": "https://github.com/example/repo", "revision": "main"}
	workspaces := map[string]string{"output": "/workspace"}

	entry, found := cache.Get("git-clone", params, workspaces)
	if found {
		t.Error("Expected cache miss, got hit")
	}

	// Test cache put and get
	taskRun := &types.TaskRun{
		TaskName:  "git-clone",
		Status:    types.StatusSucceeded,
		StartTime: time.Now().Add(-5 * time.Minute),
		EndTime:   time.Now(),
		Results:   map[string]string{"commit": "abc123", "url": "https://github.com/example/repo"},
		Logs:      []string{"Cloning repository...", "Clone successful"},
	}

	if err := cache.Put(taskRun, "git-clone", params, workspaces); err != nil {
		t.Fatalf("Failed to put cache entry: %v", err)
	}

	entry, found = cache.Get("git-clone", params, workspaces)
	if !found {
		t.Fatal("Expected cache hit, got miss")
	}

	if entry.TaskName != "git-clone" {
		t.Errorf("Expected task name 'git-clone', got '%s'", entry.TaskName)
	}

	if entry.Status != types.StatusSucceeded {
		t.Errorf("Expected status 'Succeeded', got '%s'", entry.Status)
	}

	if entry.Results["commit"] != "abc123" {
		t.Errorf("Expected commit 'abc123', got '%s'", entry.Results["commit"])
	}

	// Test cache miss with different params
	differentParams := map[string]string{"url": "https://github.com/different/repo", "revision": "main"}
	_, found = cache.Get("git-clone", differentParams, workspaces)
	if found {
		t.Error("Expected cache miss for different params, got hit")
	}

	// Test stats
	stats, err := cache.Stats()
	if err != nil {
		t.Fatalf("Failed to get stats: %v", err)
	}

	if stats.TotalEntries != 1 {
		t.Errorf("Expected 1 cache entry, got %d", stats.TotalEntries)
	}

	if stats.ByTask["git-clone"] != 1 {
		t.Errorf("Expected 1 git-clone entry, got %d", stats.ByTask["git-clone"])
	}

	// Test clear
	if err := cache.Clear(); err != nil {
		t.Fatalf("Failed to clear cache: %v", err)
	}

	stats, _ = cache.Stats()
	if stats.TotalEntries != 0 {
		t.Errorf("Expected 0 entries after clear, got %d", stats.TotalEntries)
	}
}

func TestInputHashDeterminism(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "tknctl-cache-test-*")
	defer os.RemoveAll(tmpDir)

	cache, _ := NewTaskCache(tmpDir)

	params := map[string]string{"url": "https://github.com/example/repo", "revision": "main"}
	workspaces := map[string]string{"output": "/workspace"}

	hash1 := cache.ComputeInputHash("git-clone", params, workspaces)
	hash2 := cache.ComputeInputHash("git-clone", params, workspaces)

	if hash1 != hash2 {
		t.Error("Input hash not deterministic")
	}

	// Different params should produce different hash
	differentParams := map[string]string{"url": "https://github.com/different/repo", "revision": "main"}
	hash3 := cache.ComputeInputHash("git-clone", differentParams, workspaces)

	if hash1 == hash3 {
		t.Error("Different inputs produced same hash")
	}
}
