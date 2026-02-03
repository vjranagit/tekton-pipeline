package templates

import (
	"testing"
)

func TestTemplateLibrary(t *testing.T) {
	lib, err := NewTemplateLibrary()
	if err != nil {
		t.Fatalf("Failed to create library: %v", err)
	}

	// Test listing templates
	templates := lib.List()
	if len(templates) == 0 {
		t.Error("Expected at least one template")
	}

	// Test getting specific template
	tmpl, err := lib.Get("go-app-ci-cd")
	if err != nil {
		t.Fatalf("Failed to get template: %v", err)
	}

	if tmpl.Name != "go-app-ci-cd" {
		t.Errorf("Expected template name 'go-app-ci-cd', got '%s'", tmpl.Name)
	}

	if tmpl.Category != "CI/CD" {
		t.Errorf("Expected category 'CI/CD', got '%s'", tmpl.Category)
	}

	// Test search
	results := lib.Search("python")
	found := false
	for _, r := range results {
		if r.Name == "python-test" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find 'python-test' template in search results")
	}

	// Test instantiation with variables
	variables := map[string]string{
		"repo-url":   "https://github.com/example/app",
		"image-name": "myapp:latest",
	}

	pipeline, err := lib.Instantiate("go-app-ci-cd", variables)
	if err != nil {
		t.Fatalf("Failed to instantiate template: %v", err)
	}

	if pipeline.Metadata.Name != "go-app-ci-cd" {
		t.Errorf("Expected pipeline name 'go-app-ci-cd', got '%s'", pipeline.Metadata.Name)
	}

	if len(pipeline.Spec.Tasks) == 0 {
		t.Error("Expected pipeline to have tasks")
	}

	// Test missing required variable
	_, err = lib.Instantiate("go-app-ci-cd", map[string]string{})
	if err == nil {
		t.Error("Expected error for missing required variables")
	}
}

func TestTemplateSearch(t *testing.T) {
	lib, _ := NewTemplateLibrary()

	tests := []struct {
		query    string
		expected string
	}{
		{"go", "go-app-ci-cd"},
		{"python", "python-test"},
		{"security", "container-build-scan"},
		{"kubernetes", "k8s-deploy"},
		{"deployment", "k8s-deploy"},
	}

	for _, tt := range tests {
		results := lib.Search(tt.query)
		found := false
		for _, r := range results {
			if r.Name == tt.expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Search for '%s' didn't find expected template '%s'", tt.query, tt.expected)
		}
	}
}
