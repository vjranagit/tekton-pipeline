package builder

import (
	"fmt"
	"strings"

	"github.com/vjranagit/tekton-pipeline/pkg/types"
)

// PipelineBuilder helps construct pipelines interactively
type PipelineBuilder struct {
	name        string
	description string
	params      []types.Param
	workspaces  []types.Workspace
	tasks       []types.PipelineTask
}

// NewPipelineBuilder creates a new pipeline builder
func NewPipelineBuilder(name string) *PipelineBuilder {
	return &PipelineBuilder{
		name:       name,
		params:     make([]types.Param, 0),
		workspaces: make([]types.Workspace, 0),
		tasks:      make([]types.PipelineTask, 0),
	}
}

// SetDescription sets the pipeline description
func (pb *PipelineBuilder) SetDescription(desc string) *PipelineBuilder {
	pb.description = desc
	return pb
}

// AddParam adds a parameter to the pipeline
func (pb *PipelineBuilder) AddParam(name, paramType, description, defaultValue string) *PipelineBuilder {
	param := types.Param{
		Name:        name,
		Type:        paramType,
		Description: description,
		Default:     defaultValue,
	}
	pb.params = append(pb.params, param)
	return pb
}

// AddWorkspace adds a workspace to the pipeline
func (pb *PipelineBuilder) AddWorkspace(name, description string) *PipelineBuilder {
	ws := types.Workspace{
		Name:        name,
		Description: description,
	}
	pb.workspaces = append(pb.workspaces, ws)
	return pb
}

// AddTask adds a task to the pipeline
func (pb *PipelineBuilder) AddTask(name, taskRef string) *TaskBuilder {
	return &TaskBuilder{
		pipeline: pb,
		task: types.PipelineTask{
			Name: name,
			TaskRef: types.TaskRef{
				Name: taskRef,
			},
		},
	}
}

// Build creates the final pipeline spec
func (pb *PipelineBuilder) Build() *types.PipelineSpec {
	return &types.PipelineSpec{
		APIVersion: "tekton.dev/v1",
		Kind:       "Pipeline",
		Metadata: types.Metadata{
			Name: pb.name,
		},
		Spec: types.PipelineSpecDetails{
			Description: pb.description,
			Params:      pb.params,
			Workspaces:  pb.workspaces,
			Tasks:       pb.tasks,
		},
	}
}

// Validate checks the pipeline for errors
func (pb *PipelineBuilder) Validate() error {
	if pb.name == "" {
		return fmt.Errorf("pipeline name cannot be empty")
	}

	if len(pb.tasks) == 0 {
		return fmt.Errorf("pipeline must have at least one task")
	}

	// Check for cyclic dependencies
	if err := pb.checkCycles(); err != nil {
		return err
	}

	// Check workspace bindings
	if err := pb.checkWorkspaces(); err != nil {
		return err
	}

	return nil
}

// checkCycles detects cyclic dependencies in the DAG
func (pb *PipelineBuilder) checkCycles() error {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	for _, task := range pb.tasks {
		if !visited[task.Name] {
			if pb.hasCycle(task.Name, visited, recStack) {
				return fmt.Errorf("cyclic dependency detected involving task: %s", task.Name)
			}
		}
	}

	return nil
}

// hasCycle performs DFS to detect cycles
func (pb *PipelineBuilder) hasCycle(taskName string, visited, recStack map[string]bool) bool {
	visited[taskName] = true
	recStack[taskName] = true

	task := pb.findTask(taskName)
	if task == nil {
		return false
	}

	for _, dep := range task.RunAfter {
		if !visited[dep] {
			if pb.hasCycle(dep, visited, recStack) {
				return true
			}
		} else if recStack[dep] {
			return true
		}
	}

	recStack[taskName] = false
	return false
}

// findTask finds a task by name
func (pb *PipelineBuilder) findTask(name string) *types.PipelineTask {
	for i := range pb.tasks {
		if pb.tasks[i].Name == name {
			return &pb.tasks[i]
		}
	}
	return nil
}

// checkWorkspaces validates workspace bindings
func (pb *PipelineBuilder) checkWorkspaces() error {
	pipelineWorkspaces := make(map[string]bool)
	for _, ws := range pb.workspaces {
		pipelineWorkspaces[ws.Name] = true
	}

	for _, task := range pb.tasks {
		for _, binding := range task.Workspaces {
			if !pipelineWorkspaces[binding.Workspace] {
				return fmt.Errorf("task %s references undefined workspace: %s",
					task.Name, binding.Workspace)
			}
		}
	}

	return nil
}

// ToASCII generates an ASCII representation of the pipeline DAG
func (pb *PipelineBuilder) ToASCII() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Pipeline: %s\n\n", pb.name))

	if pb.description != "" {
		sb.WriteString(fmt.Sprintf("%s\n\n", pb.description))
	}

	// Group tasks by dependency level
	levels := pb.computeLevels()

	for level := 0; level <= len(levels); level++ {
		tasks := levels[level]
		if len(tasks) == 0 {
			continue
		}

		sb.WriteString(fmt.Sprintf("Stage %d:\n", level+1))
		for _, task := range tasks {
			sb.WriteString(fmt.Sprintf("  ├─ %s (%s)\n", task.Name, task.TaskRef.Name))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// computeLevels assigns tasks to execution levels
func (pb *PipelineBuilder) computeLevels() map[int][]types.PipelineTask {
	levels := make(map[int][]types.PipelineTask)
	taskLevels := make(map[string]int)

	// Calculate level for each task
	for _, task := range pb.tasks {
		level := pb.calculateTaskLevel(task, taskLevels)
		taskLevels[task.Name] = level
		levels[level] = append(levels[level], task)
	}

	return levels
}

// calculateTaskLevel computes the execution level of a task
func (pb *PipelineBuilder) calculateTaskLevel(task types.PipelineTask, levels map[string]int) int {
	if len(task.RunAfter) == 0 {
		return 0
	}

	maxLevel := -1
	for _, dep := range task.RunAfter {
		if depLevel, ok := levels[dep]; ok {
			if depLevel > maxLevel {
				maxLevel = depLevel
			}
		} else {
			depTask := pb.findTask(dep)
			if depTask != nil {
				depLevel := pb.calculateTaskLevel(*depTask, levels)
				levels[dep] = depLevel
				if depLevel > maxLevel {
					maxLevel = depLevel
				}
			}
		}
	}

	return maxLevel + 1
}

// TaskBuilder helps configure a pipeline task
type TaskBuilder struct {
	pipeline *PipelineBuilder
	task     types.PipelineTask
}

// WithParam adds a parameter to the task
func (tb *TaskBuilder) WithParam(name, value string) *TaskBuilder {
	tb.task.Params = append(tb.task.Params, types.TaskParam{
		Name:  name,
		Value: value,
	})
	return tb
}

// WithWorkspace binds a workspace to the task
func (tb *TaskBuilder) WithWorkspace(name, workspace string) *TaskBuilder {
	tb.task.Workspaces = append(tb.task.Workspaces, types.WorkspaceBinding{
		Name:      name,
		Workspace: workspace,
	})
	return tb
}

// RunAfter adds a dependency
func (tb *TaskBuilder) RunAfter(tasks ...string) *TaskBuilder {
	tb.task.RunAfter = append(tb.task.RunAfter, tasks...)
	return tb
}

// Done completes task configuration and returns to pipeline builder
func (tb *TaskBuilder) Done() *PipelineBuilder {
	tb.pipeline.tasks = append(tb.pipeline.tasks, tb.task)
	return tb.pipeline
}
