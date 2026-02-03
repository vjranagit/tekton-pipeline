package catalog

import (
	"testing"
)

func TestNewLocalCatalog(t *testing.T) {
	cat, err := NewLocalCatalog()
	if err != nil {
		t.Fatalf("Failed to create catalog: %v", err)
	}

	if cat == nil {
		t.Fatal("Catalog is nil")
	}
}

func TestList(t *testing.T) {
	cat, err := NewLocalCatalog()
	if err != nil {
		t.Fatalf("Failed to create catalog: %v", err)
	}

	tasks, err := cat.List()
	if err != nil {
		t.Fatalf("Failed to list tasks: %v", err)
	}

	if len(tasks) == 0 {
		t.Error("Expected tasks in catalog, got none")
	}

	t.Logf("Found %d tasks in catalog", len(tasks))
}

func TestSearch(t *testing.T) {
	cat, err := NewLocalCatalog()
	if err != nil {
		t.Fatalf("Failed to create catalog: %v", err)
	}

	tests := []struct {
		query       string
		expectFound bool
	}{
		{"git", true},
		{"build", true},
		{"nonexistent", false},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			results, err := cat.Search(tt.query)
			if err != nil {
				t.Fatalf("Search failed: %v", err)
			}

			found := len(results) > 0
			if found != tt.expectFound {
				t.Errorf("Search(%q) found=%v, expected=%v", tt.query, found, tt.expectFound)
			}
		})
	}
}

func TestGet(t *testing.T) {
	cat, err := NewLocalCatalog()
	if err != nil {
		t.Fatalf("Failed to create catalog: %v", err)
	}

	task, err := cat.Get("git-clone", "")
	if err != nil {
		t.Fatalf("Failed to get task: %v", err)
	}

	if task == nil {
		t.Fatal("Task is nil")
	}

	if task.Name() != "git-clone" {
		t.Errorf("Expected task name 'git-clone', got %q", task.Name())
	}
}

func TestGetInvalidTask(t *testing.T) {
	cat, err := NewLocalCatalog()
	if err != nil {
		t.Fatalf("Failed to create catalog: %v", err)
	}

	_, err = cat.Get("nonexistent-task", "")
	if err == nil {
		t.Error("Expected error for nonexistent task, got nil")
	}
}
