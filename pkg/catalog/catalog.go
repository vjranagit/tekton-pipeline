package catalog

import (
	"context"
	"embed"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/vjranagit/tekton-pipeline/pkg/types"
	"gopkg.in/yaml.v3"
)

//go:embed tasks/*.yaml
var embeddedTasks embed.FS

// LocalCatalog implements the Catalog interface with embedded tasks
type LocalCatalog struct {
	mu    sync.RWMutex
	tasks map[string]*types.TaskSpec
	index map[string]types.TaskInfo
}

// NewLocalCatalog creates a new catalog instance
func NewLocalCatalog() (*LocalCatalog, error) {
	c := &LocalCatalog{
		tasks: make(map[string]*types.TaskSpec),
		index: make(map[string]types.TaskInfo),
	}

	if err := c.loadEmbeddedTasks(); err != nil {
		return nil, fmt.Errorf("failed to load embedded tasks: %w", err)
	}

	return c, nil
}

// loadEmbeddedTasks loads all embedded task definitions
func (c *LocalCatalog) loadEmbeddedTasks() error {
	entries, err := embeddedTasks.ReadDir("tasks")
	if err != nil {
		return fmt.Errorf("failed to read tasks directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}

		data, err := embeddedTasks.ReadFile(filepath.Join("tasks", entry.Name()))
		if err != nil {
			return fmt.Errorf("failed to read task file %s: %w", entry.Name(), err)
		}

		var task types.TaskSpec
		if err := yaml.Unmarshal(data, &task); err != nil {
			return fmt.Errorf("failed to parse task %s: %w", entry.Name(), err)
		}

		// Create index entry
		version := task.Metadata.Labels["app.kubernetes.io/version"]
		if version == "" {
			version = "0.1"
		}

		key := fmt.Sprintf("%s:%s", task.Metadata.Name, version)
		c.tasks[key] = &task

		info := types.TaskInfo{
			Name:        task.Metadata.Name,
			Version:     version,
			Description: task.Spec.Description,
			Category:    task.Metadata.Annotations["tekton.dev/categories"],
			MinPipeline: task.Metadata.Annotations["tekton.dev/pipelines.minVersion"],
		}

		if tags := task.Metadata.Annotations["tekton.dev/tags"]; tags != "" {
			info.Tags = strings.Split(tags, ",")
			for i := range info.Tags {
				info.Tags[i] = strings.TrimSpace(info.Tags[i])
			}
		}

		if platforms := task.Metadata.Annotations["tekton.dev/platforms"]; platforms != "" {
			info.Platforms = strings.Split(platforms, ",")
			for i := range info.Platforms {
				info.Platforms[i] = strings.TrimSpace(info.Platforms[i])
			}
		}

		c.index[key] = info
	}

	return nil
}

// Search finds tasks matching the query
func (c *LocalCatalog) Search(query string) ([]types.TaskInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	query = strings.ToLower(query)
	var results []types.TaskInfo

	for _, info := range c.index {
		if c.matches(info, query) {
			results = append(results, info)
		}
	}

	return results, nil
}

// matches checks if task info matches the query
func (c *LocalCatalog) matches(info types.TaskInfo, query string) bool {
	// Match name
	if strings.Contains(strings.ToLower(info.Name), query) {
		return true
	}

	// Match description
	if strings.Contains(strings.ToLower(info.Description), query) {
		return true
	}

	// Match category
	if strings.Contains(strings.ToLower(info.Category), query) {
		return true
	}

	// Match tags
	for _, tag := range info.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}

	return false
}

// Get retrieves a specific task by name and version
func (c *LocalCatalog) Get(name, version string) (types.Task, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if version == "" {
		version = c.latestVersion(name)
	}

	key := fmt.Sprintf("%s:%s", name, version)
	spec, ok := c.tasks[key]
	if !ok {
		return nil, fmt.Errorf("task %s not found", key)
	}

	return &catalogTask{
		name:    name,
		version: version,
		spec:    spec,
	}, nil
}

// latestVersion finds the latest version of a task
func (c *LocalCatalog) latestVersion(name string) string {
	latest := "0.1"
	for key := range c.tasks {
		parts := strings.Split(key, ":")
		if len(parts) == 2 && parts[0] == name {
			if parts[1] > latest {
				latest = parts[1]
			}
		}
	}
	return latest
}

// List returns all tasks in the catalog
func (c *LocalCatalog) List() ([]types.TaskInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	results := make([]types.TaskInfo, 0, len(c.index))
	for _, info := range c.index {
		results = append(results, info)
	}

	return results, nil
}

// Install adds a task from an external source
func (c *LocalCatalog) Install(source string) error {
	// This would be implemented to fetch from remote sources
	return fmt.Errorf("install from remote sources not yet implemented")
}

// catalogTask implements the Task interface
type catalogTask struct {
	name    string
	version string
	spec    *types.TaskSpec
}

func (t *catalogTask) Name() string {
	return t.name
}

func (t *catalogTask) Version() string {
	return t.version
}

func (t *catalogTask) Spec() *types.TaskSpec {
	return t.spec
}

func (t *catalogTask) Execute(ctx context.Context, params map[string]string, workspaces map[string]string) (*types.TaskRun, error) {
	// Execution is handled by the Runner, not the Task itself
	return nil, fmt.Errorf("use Runner.RunTask() to execute tasks")
}
