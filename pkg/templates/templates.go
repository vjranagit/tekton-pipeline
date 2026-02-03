package templates

import (
	"embed"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/vjranagit/tekton-pipeline/pkg/builder"
	"github.com/vjranagit/tekton-pipeline/pkg/types"
	"gopkg.in/yaml.v3"
)

//go:embed templates/*
var embeddedTemplates embed.FS

// Template represents a pipeline template
type Template struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Category    string            `yaml:"category"`
	Tags        []string          `yaml:"tags"`
	Variables   []Variable        `yaml:"variables"`
	Pipeline    types.PipelineSpec `yaml:"pipeline"`
}

// Variable represents a template variable
type Variable struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Default     string `yaml:"default"`
	Required    bool   `yaml:"required"`
}

// TemplateLibrary manages pipeline templates
type TemplateLibrary struct {
	templates map[string]*Template
}

// NewTemplateLibrary creates a new template library
func NewTemplateLibrary() (*TemplateLibrary, error) {
	lib := &TemplateLibrary{
		templates: make(map[string]*Template),
	}

	if err := lib.loadEmbeddedTemplates(); err != nil {
		return nil, err
	}

	// Add built-in code templates
	lib.addBuiltInTemplates()

	return lib, nil
}

// loadEmbeddedTemplates loads templates from embedded files
func (tl *TemplateLibrary) loadEmbeddedTemplates() error {
	entries, err := embeddedTemplates.ReadDir("templates")
	if err != nil {
		// Directory might not exist yet, that's okay
		return nil
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}

		data, err := embeddedTemplates.ReadFile(filepath.Join("templates", entry.Name()))
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", entry.Name(), err)
		}

		var tmpl Template
		if err := yaml.Unmarshal(data, &tmpl); err != nil {
			return fmt.Errorf("failed to parse template %s: %w", entry.Name(), err)
		}

		tl.templates[tmpl.Name] = &tmpl
	}

	return nil
}

// addBuiltInTemplates adds programmatically defined templates
func (tl *TemplateLibrary) addBuiltInTemplates() {
	// Go Application CI/CD
	tl.templates["go-app-ci-cd"] = &Template{
		Name:        "go-app-ci-cd",
		Description: "Complete CI/CD pipeline for Go applications",
		Category:    "CI/CD",
		Tags:        []string{"go", "docker", "kubernetes"},
		Variables: []Variable{
			{Name: "repo-url", Description: "Git repository URL", Required: true},
			{Name: "image-name", Description: "Docker image name", Required: true},
			{Name: "k8s-namespace", Description: "Kubernetes namespace", Default: "default"},
		},
		Pipeline: *buildGoAppPipeline(),
	}

	// Python Application Test
	tl.templates["python-test"] = &Template{
		Name:        "python-test",
		Description: "Python application testing pipeline with pytest",
		Category:    "Testing",
		Tags:        []string{"python", "pytest", "testing"},
		Variables: []Variable{
			{Name: "repo-url", Description: "Git repository URL", Required: true},
			{Name: "python-version", Description: "Python version", Default: "3.11"},
		},
		Pipeline: *buildPythonTestPipeline(),
	}

	// Container Build and Scan
	tl.templates["container-build-scan"] = &Template{
		Name:        "container-build-scan",
		Description: "Build container image and scan for vulnerabilities",
		Category:    "Security",
		Tags:        []string{"docker", "security", "trivy"},
		Variables: []Variable{
			{Name: "repo-url", Description: "Git repository URL", Required: true},
			{Name: "image-name", Description: "Docker image name", Required: true},
			{Name: "dockerfile", Description: "Path to Dockerfile", Default: "./Dockerfile"},
		},
		Pipeline: *buildContainerScanPipeline(),
	}

	// Kubernetes Deployment
	tl.templates["k8s-deploy"] = &Template{
		Name:        "k8s-deploy",
		Description: "Deploy application to Kubernetes",
		Category:    "Deployment",
		Tags:        []string{"kubernetes", "helm", "deployment"},
		Variables: []Variable{
			{Name: "repo-url", Description: "Git repository URL", Required: true},
			{Name: "image-name", Description: "Docker image name", Required: true},
			{Name: "helm-chart", Description: "Helm chart path", Required: true},
			{Name: "k8s-namespace", Description: "Kubernetes namespace", Default: "default"},
		},
		Pipeline: *buildK8sDeployPipeline(),
	}

	// Full Stack Build Test Deploy
	tl.templates["full-stack-btd"] = &Template{
		Name:        "full-stack-btd",
		Description: "Full stack: Build, Test, Deploy with notifications",
		Category:    "CI/CD",
		Tags:        []string{"complete", "slack", "monitoring"},
		Variables: []Variable{
			{Name: "repo-url", Description: "Git repository URL", Required: true},
			{Name: "image-name", Description: "Docker image name", Required: true},
			{Name: "slack-webhook", Description: "Slack webhook URL", Required: false},
		},
		Pipeline: *buildFullStackPipeline(),
	}
}

// buildGoAppPipeline creates a Go app CI/CD pipeline
func buildGoAppPipeline() *types.PipelineSpec {
	pb := builder.NewPipelineBuilder("go-app-ci-cd")
	pb.SetDescription("Build, test, and deploy Go application")
	pb.AddParam("repo-url", "string", "Git repository URL", "")
	pb.AddParam("image-name", "string", "Docker image name", "")
	pb.AddWorkspace("source", "Shared workspace for source code")

	pb.AddTask("fetch-source", "git-clone").
		WithParam("url", "$(params.repo-url)").
		WithWorkspace("output", "source").
		Done()

	pb.AddTask("build-image", "buildah").
		WithParam("IMAGE", "$(params.image-name)").
		WithWorkspace("source", "source").
		RunAfter("fetch-source").
		Done()

	pb.AddTask("scan-image", "trivy-scan").
		WithParam("IMAGE", "$(params.image-name)").
		RunAfter("build-image").
		Done()

	pb.AddTask("deploy", "kubectl").
		WithParam("script", "kubectl set image deployment/myapp app=$(params.image-name)").
		RunAfter("scan-image").
		Done()

	return pb.Build()
}

// buildPythonTestPipeline creates a Python testing pipeline
func buildPythonTestPipeline() *types.PipelineSpec {
	pb := builder.NewPipelineBuilder("python-test")
	pb.SetDescription("Test Python application with pytest")
	pb.AddParam("repo-url", "string", "Git repository URL", "")
	pb.AddWorkspace("source", "Shared workspace for source code")

	pb.AddTask("fetch-source", "git-clone").
		WithParam("url", "$(params.repo-url)").
		WithWorkspace("output", "source").
		Done()

	pb.AddTask("run-tests", "pytest").
		WithWorkspace("source", "source").
		RunAfter("fetch-source").
		Done()

	return pb.Build()
}

// buildContainerScanPipeline creates a container build and scan pipeline
func buildContainerScanPipeline() *types.PipelineSpec {
	pb := builder.NewPipelineBuilder("container-build-scan")
	pb.SetDescription("Build and scan container image")
	pb.AddParam("repo-url", "string", "Git repository URL", "")
	pb.AddParam("image-name", "string", "Docker image name", "")
	pb.AddWorkspace("source", "Shared workspace for source code")

	pb.AddTask("fetch-source", "git-clone").
		WithParam("url", "$(params.repo-url)").
		WithWorkspace("output", "source").
		Done()

	pb.AddTask("build", "docker-build").
		WithParam("IMAGE", "$(params.image-name)").
		WithWorkspace("source", "source").
		RunAfter("fetch-source").
		Done()

	pb.AddTask("scan", "trivy-scan").
		WithParam("IMAGE", "$(params.image-name)").
		RunAfter("build").
		Done()

	return pb.Build()
}

// buildK8sDeployPipeline creates a Kubernetes deployment pipeline
func buildK8sDeployPipeline() *types.PipelineSpec {
	pb := builder.NewPipelineBuilder("k8s-deploy")
	pb.SetDescription("Deploy to Kubernetes using Helm")
	pb.AddParam("repo-url", "string", "Git repository URL", "")
	pb.AddParam("helm-chart", "string", "Helm chart path", "")
	pb.AddWorkspace("source", "Shared workspace for source code")

	pb.AddTask("fetch-source", "git-clone").
		WithParam("url", "$(params.repo-url)").
		WithWorkspace("output", "source").
		Done()

	pb.AddTask("deploy", "helm-upgrade").
		WithParam("chart", "$(params.helm-chart)").
		WithWorkspace("source", "source").
		RunAfter("fetch-source").
		Done()

	return pb.Build()
}

// buildFullStackPipeline creates a complete CI/CD pipeline
func buildFullStackPipeline() *types.PipelineSpec {
	pb := builder.NewPipelineBuilder("full-stack-btd")
	pb.SetDescription("Complete Build, Test, Deploy with notifications")
	pb.AddParam("repo-url", "string", "Git repository URL", "")
	pb.AddParam("image-name", "string", "Docker image name", "")
	pb.AddWorkspace("source", "Shared workspace for source code")

	pb.AddTask("fetch-source", "git-clone").
		WithParam("url", "$(params.repo-url)").
		WithWorkspace("output", "source").
		Done()

	pb.AddTask("build", "buildah").
		WithParam("IMAGE", "$(params.image-name)").
		WithWorkspace("source", "source").
		RunAfter("fetch-source").
		Done()

	pb.AddTask("scan", "trivy-scan").
		WithParam("IMAGE", "$(params.image-name)").
		RunAfter("build").
		Done()

	pb.AddTask("deploy", "kubectl").
		WithParam("script", "kubectl set image deployment/myapp app=$(params.image-name)").
		RunAfter("scan").
		Done()

	pb.AddTask("notify", "send-slack").
		WithParam("message", "Deployment completed: $(params.image-name)").
		RunAfter("deploy").
		Done()

	return pb.Build()
}

// List returns all available templates
func (tl *TemplateLibrary) List() []Template {
	templates := make([]Template, 0, len(tl.templates))
	for _, tmpl := range tl.templates {
		templates = append(templates, *tmpl)
	}
	return templates
}

// Get retrieves a template by name
func (tl *TemplateLibrary) Get(name string) (*Template, error) {
	tmpl, ok := tl.templates[name]
	if !ok {
		return nil, fmt.Errorf("template '%s' not found", name)
	}
	return tmpl, nil
}

// Search finds templates matching query
func (tl *TemplateLibrary) Search(query string) []Template {
	query = strings.ToLower(query)
	var results []Template

	for _, tmpl := range tl.templates {
		if tl.matchesQuery(tmpl, query) {
			results = append(results, *tmpl)
		}
	}

	return results
}

// matchesQuery checks if template matches search query
func (tl *TemplateLibrary) matchesQuery(tmpl *Template, query string) bool {
	if strings.Contains(strings.ToLower(tmpl.Name), query) {
		return true
	}
	if strings.Contains(strings.ToLower(tmpl.Description), query) {
		return true
	}
	if strings.Contains(strings.ToLower(tmpl.Category), query) {
		return true
	}
	for _, tag := range tmpl.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

// Instantiate creates a pipeline from template with variable substitution
func (tl *TemplateLibrary) Instantiate(templateName string, variables map[string]string) (*types.PipelineSpec, error) {
	tmpl, err := tl.Get(templateName)
	if err != nil {
		return nil, err
	}

	// Validate required variables
	for _, v := range tmpl.Variables {
		if v.Required {
			if _, ok := variables[v.Name]; !ok {
				return nil, fmt.Errorf("required variable '%s' not provided", v.Name)
			}
		}
	}

	// Apply defaults
	for _, v := range tmpl.Variables {
		if _, ok := variables[v.Name]; !ok && v.Default != "" {
			variables[v.Name] = v.Default
		}
	}

	// Clone the pipeline spec
	pipeline := tmpl.Pipeline

	// Substitute variables in pipeline parameters
	for i := range pipeline.Spec.Params {
		pipeline.Spec.Params[i].Default = substituteVariables(pipeline.Spec.Params[i].Default, variables)
	}

	return &pipeline, nil
}

// substituteVariables replaces variable references with values
func substituteVariables(text string, variables map[string]string) string {
	for k, v := range variables {
		text = strings.ReplaceAll(text, fmt.Sprintf("{{%s}}", k), v)
	}
	return text
}
