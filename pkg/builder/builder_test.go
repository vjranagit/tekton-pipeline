package builder

import (
	"testing"
)

func TestNewPipelineBuilder(t *testing.T) {
	pb := NewPipelineBuilder("test-pipeline")
	if pb == nil {
		t.Fatal("PipelineBuilder is nil")
	}

	if pb.name != "test-pipeline" {
		t.Errorf("Expected name 'test-pipeline', got %q", pb.name)
	}
}

func TestAddParam(t *testing.T) {
	pb := NewPipelineBuilder("test")
	pb.AddParam("git-url", "string", "Git repository URL", "")

	if len(pb.params) != 1 {
		t.Errorf("Expected 1 param, got %d", len(pb.params))
	}

	if pb.params[0].Name != "git-url" {
		t.Errorf("Expected param name 'git-url', got %q", pb.params[0].Name)
	}
}

func TestAddWorkspace(t *testing.T) {
	pb := NewPipelineBuilder("test")
	pb.AddWorkspace("source", "Source code workspace")

	if len(pb.workspaces) != 1 {
		t.Errorf("Expected 1 workspace, got %d", len(pb.workspaces))
	}

	if pb.workspaces[0].Name != "source" {
		t.Errorf("Expected workspace name 'source', got %q", pb.workspaces[0].Name)
	}
}

func TestAddTask(t *testing.T) {
	pb := NewPipelineBuilder("test")
	pb.AddTask("fetch", "git-clone").
		WithParam("url", "https://github.com/example/repo").
		WithWorkspace("output", "source").
		Done()

	if len(pb.tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(pb.tasks))
	}

	task := pb.tasks[0]
	if task.Name != "fetch" {
		t.Errorf("Expected task name 'fetch', got %q", task.Name)
	}

	if task.TaskRef.Name != "git-clone" {
		t.Errorf("Expected taskRef 'git-clone', got %q", task.TaskRef.Name)
	}
}

func TestValidateEmptyPipeline(t *testing.T) {
	pb := NewPipelineBuilder("")
	err := pb.Validate()

	if err == nil {
		t.Error("Expected validation error for empty pipeline name")
	}
}

func TestValidateNoTasks(t *testing.T) {
	pb := NewPipelineBuilder("test")
	err := pb.Validate()

	if err == nil {
		t.Error("Expected validation error for pipeline with no tasks")
	}
}

func TestCheckCyclicDependency(t *testing.T) {
	pb := NewPipelineBuilder("test")
	pb.AddWorkspace("source", "Source code")

	// Create cyclic dependency: A -> B -> C -> A
	pb.AddTask("task-a", "git-clone").
		RunAfter("task-c").
		Done()

	pb.AddTask("task-b", "buildah").
		RunAfter("task-a").
		Done()

	pb.AddTask("task-c", "kubectl").
		RunAfter("task-b").
		Done()

	err := pb.Validate()
	if err == nil {
		t.Error("Expected validation error for cyclic dependency")
	}
}

func TestValidPipeline(t *testing.T) {
	pb := NewPipelineBuilder("test")
	pb.AddWorkspace("source", "Source code")

	pb.AddTask("fetch", "git-clone").
		WithWorkspace("output", "source").
		Done()

	pb.AddTask("build", "buildah").
		WithWorkspace("source", "source").
		RunAfter("fetch").
		Done()

	err := pb.Validate()
	if err != nil {
		t.Errorf("Unexpected validation error: %v", err)
	}
}

func TestBuild(t *testing.T) {
	pb := NewPipelineBuilder("test-pipeline")
	pb.SetDescription("Test pipeline description")
	pb.AddParam("git-url", "string", "Git URL", "")
	pb.AddWorkspace("source", "Source code")
	pb.AddTask("fetch", "git-clone").Done()

	spec := pb.Build()

	if spec.Metadata.Name != "test-pipeline" {
		t.Errorf("Expected pipeline name 'test-pipeline', got %q", spec.Metadata.Name)
	}

	if spec.Spec.Description != "Test pipeline description" {
		t.Errorf("Expected description to match")
	}

	if len(spec.Spec.Params) != 1 {
		t.Errorf("Expected 1 param in spec, got %d", len(spec.Spec.Params))
	}

	if len(spec.Spec.Tasks) != 1 {
		t.Errorf("Expected 1 task in spec, got %d", len(spec.Spec.Tasks))
	}
}

func TestComputeLevels(t *testing.T) {
	pb := NewPipelineBuilder("test")
	pb.AddWorkspace("source", "Source")

	pb.AddTask("task-a", "git-clone").Done()
	pb.AddTask("task-b", "buildah").RunAfter("task-a").Done()
	pb.AddTask("task-c", "kubectl").RunAfter("task-b").Done()

	levels := pb.computeLevels()

	// task-a should be at level 0
	// task-b should be at level 1
	// task-c should be at level 2
	if len(levels[0]) != 1 || levels[0][0].Name != "task-a" {
		t.Error("task-a should be at level 0")
	}

	if len(levels[1]) != 1 || levels[1][0].Name != "task-b" {
		t.Error("task-b should be at level 1")
	}

	if len(levels[2]) != 1 || levels[2][0].Name != "task-c" {
		t.Error("task-c should be at level 2")
	}
}
