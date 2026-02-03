package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/vjranagit/tekton-pipeline/pkg/types"
)

// CacheEntry represents a cached task result
type CacheEntry struct {
	TaskName   string                 `json:"task_name"`
	InputHash  string                 `json:"input_hash"`
	Params     map[string]string      `json:"params"`
	Results    map[string]string      `json:"results"`
	Status     types.RunStatus        `json:"status"`
	CachedAt   time.Time              `json:"cached_at"`
	Duration   time.Duration          `json:"duration"`
	Logs       []string               `json:"logs"`
}

// TaskCache manages cached task results
type TaskCache struct {
	cacheDir string
}

// NewTaskCache creates a new task cache
func NewTaskCache(cacheDir string) (*TaskCache, error) {
	if cacheDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		cacheDir = filepath.Join(home, ".tknctl", "cache")
	}

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	return &TaskCache{cacheDir: cacheDir}, nil
}

// ComputeInputHash creates a deterministic hash of task inputs
func (tc *TaskCache) ComputeInputHash(taskName string, params map[string]string, workspaces map[string]string) string {
	// Create a deterministic representation of inputs
	type hashInput struct {
		TaskName   string
		Params     map[string]string
		Workspaces map[string]string
	}

	input := hashInput{
		TaskName:   taskName,
		Params:     params,
		Workspaces: workspaces,
	}

	// Sort maps for deterministic JSON
	data, _ := json.Marshal(input)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// Get retrieves a cached task result if available
func (tc *TaskCache) Get(taskName string, params map[string]string, workspaces map[string]string) (*CacheEntry, bool) {
	hash := tc.ComputeInputHash(taskName, params, workspaces)
	cachePath := filepath.Join(tc.cacheDir, fmt.Sprintf("%s_%s.json", taskName, hash[:16]))

	data, err := os.ReadFile(cachePath)
	if err != nil {
		return nil, false
	}

	var entry CacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, false
	}

	// Check if cache is still valid (e.g., not too old)
	if time.Since(entry.CachedAt) > 7*24*time.Hour {
		// Cache expired after 7 days
		return nil, false
	}

	return &entry, true
}

// Put stores a task result in the cache
func (tc *TaskCache) Put(taskRun *types.TaskRun, taskName string, params map[string]string, workspaces map[string]string) error {
	hash := tc.ComputeInputHash(taskName, params, workspaces)
	
	entry := CacheEntry{
		TaskName:  taskName,
		InputHash: hash,
		Params:    params,
		Results:   taskRun.Results,
		Status:    taskRun.Status,
		CachedAt:  time.Now(),
		Duration:  taskRun.EndTime.Sub(taskRun.StartTime),
		Logs:      taskRun.Logs,
	}

	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cache entry: %w", err)
	}

	cachePath := filepath.Join(tc.cacheDir, fmt.Sprintf("%s_%s.json", taskName, hash[:16]))
	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write cache file: %w", err)
	}

	return nil
}

// Clear removes all cached entries
func (tc *TaskCache) Clear() error {
	entries, err := os.ReadDir(tc.cacheDir)
	if err != nil {
		return fmt.Errorf("failed to read cache directory: %w", err)
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".json" {
			path := filepath.Join(tc.cacheDir, entry.Name())
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to remove cache file %s: %w", entry.Name(), err)
			}
		}
	}

	return nil
}

// Stats returns cache statistics
func (tc *TaskCache) Stats() (CacheStats, error) {
	stats := CacheStats{
		TotalEntries: 0,
		TotalSize:    0,
		ByTask:       make(map[string]int),
	}

	entries, err := os.ReadDir(tc.cacheDir)
	if err != nil {
		return stats, fmt.Errorf("failed to read cache directory: %w", err)
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		stats.TotalEntries++
		stats.TotalSize += info.Size()

		// Extract task name from filename
		data, err := os.ReadFile(filepath.Join(tc.cacheDir, entry.Name()))
		if err != nil {
			continue
		}

		var cached CacheEntry
		if err := json.Unmarshal(data, &cached); err != nil {
			continue
		}

		stats.ByTask[cached.TaskName]++
		stats.OldestEntry = cached.CachedAt
		if stats.NewestEntry.IsZero() || cached.CachedAt.After(stats.NewestEntry) {
			stats.NewestEntry = cached.CachedAt
		}
	}

	return stats, nil
}

// CacheStats provides cache statistics
type CacheStats struct {
	TotalEntries int
	TotalSize    int64
	ByTask       map[string]int
	OldestEntry  time.Time
	NewestEntry  time.Time
}

// FormatSize formats byte size in human-readable format
func (cs CacheStats) FormatSize() string {
	const unit = 1024
	if cs.TotalSize < unit {
		return fmt.Sprintf("%d B", cs.TotalSize)
	}
	div, exp := int64(unit), 0
	for n := cs.TotalSize / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(cs.TotalSize)/float64(div), "KMGTPE"[exp])
}
