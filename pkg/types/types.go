package types

import (
	"context"
	"time"
)

// TaskSpec defines the specification for a Tekton task
type TaskSpec struct {
	APIVersion  string                 `yaml:"apiVersion"`
	Kind        string                 `yaml:"kind"`
	Metadata    Metadata               `yaml:"metadata"`
	Spec        TaskSpecDetails        `yaml:"spec"`
}

// Metadata contains task metadata
type Metadata struct {
	Name        string            `yaml:"name"`
	Labels      map[string]string `yaml:"labels,omitempty"`
	Annotations map[string]string `yaml:"annotations,omitempty"`
}

// TaskSpecDetails contains the actual task definition
type TaskSpecDetails struct {
	Description string      `yaml:"description,omitempty"`
	Params      []Param     `yaml:"params,omitempty"`
	Workspaces  []Workspace `yaml:"workspaces,omitempty"`
	Steps       []Step      `yaml:"steps"`
	Results     []Result    `yaml:"results,omitempty"`
}

// Param defines a task parameter
type Param struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type,omitempty"`
	Description string `yaml:"description,omitempty"`
	Default     string `yaml:"default,omitempty"`
}

// Workspace defines a shared volume for tasks
type Workspace struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
	Optional    bool   `yaml:"optional,omitempty"`
	MountPath   string `yaml:"mountPath,omitempty"`
}

// Step defines a single step in a task
type Step struct {
	Name       string            `yaml:"name"`
	Image      string            `yaml:"image"`
	Command    []string          `yaml:"command,omitempty"`
	Args       []string          `yaml:"args,omitempty"`
	Env        []EnvVar          `yaml:"env,omitempty"`
	WorkingDir string            `yaml:"workingDir,omitempty"`
	Script     string            `yaml:"script,omitempty"`
}

// EnvVar defines an environment variable
type EnvVar struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

// Result defines a task result output
type Result struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
	Type        string `yaml:"type,omitempty"`
}

// PipelineSpec defines a Tekton pipeline
type PipelineSpec struct {
	APIVersion string              `yaml:"apiVersion"`
	Kind       string              `yaml:"kind"`
	Metadata   Metadata            `yaml:"metadata"`
	Spec       PipelineSpecDetails `yaml:"spec"`
}

// PipelineSpecDetails contains pipeline definition
type PipelineSpecDetails struct {
	Description string          `yaml:"description,omitempty"`
	Params      []Param         `yaml:"params,omitempty"`
	Workspaces  []Workspace     `yaml:"workspaces,omitempty"`
	Tasks       []PipelineTask  `yaml:"tasks"`
	Results     []Result        `yaml:"results,omitempty"`
}

// PipelineTask defines a task reference in a pipeline
type PipelineTask struct {
	Name       string            `yaml:"name"`
	TaskRef    TaskRef           `yaml:"taskRef,omitempty"`
	Params     []TaskParam       `yaml:"params,omitempty"`
	Workspaces []WorkspaceBinding `yaml:"workspaces,omitempty"`
	RunAfter   []string          `yaml:"runAfter,omitempty"`
	When       []WhenExpression  `yaml:"when,omitempty"`
}

// TaskRef references a task by name
type TaskRef struct {
	Name string `yaml:"name"`
	Kind string `yaml:"kind,omitempty"`
}

// TaskParam binds a parameter value
type TaskParam struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

// WorkspaceBinding binds a workspace
type WorkspaceBinding struct {
	Name      string `yaml:"name"`
	Workspace string `yaml:"workspace"`
}

// WhenExpression defines conditional execution
type WhenExpression struct {
	Input    string   `yaml:"input"`
	Operator string   `yaml:"operator"`
	Values   []string `yaml:"values"`
}

// TaskRun represents a running task instance
type TaskRun struct {
	TaskName   string
	Params     map[string]string
	Workspaces map[string]string
	StartTime  time.Time
	EndTime    time.Time
	Status     RunStatus
	Results    map[string]string
	Logs       []string
}

// PipelineRun represents a running pipeline instance
type PipelineRun struct {
	PipelineName string
	Params       map[string]string
	Workspaces   map[string]string
	StartTime    time.Time
	EndTime      time.Time
	Status       RunStatus
	TaskRuns     []*TaskRun
}

// RunStatus represents execution status
type RunStatus string

const (
	StatusPending   RunStatus = "Pending"
	StatusRunning   RunStatus = "Running"
	StatusSucceeded RunStatus = "Succeeded"
	StatusFailed    RunStatus = "Failed"
	StatusSkipped   RunStatus = "Skipped"
)

// Task interface defines task operations
type Task interface {
	Name() string
	Version() string
	Spec() *TaskSpec
	Execute(ctx context.Context, params map[string]string, workspaces map[string]string) (*TaskRun, error)
}

// Pipeline interface defines pipeline operations
type Pipeline interface {
	Name() string
	Spec() *PipelineSpec
	Validate() error
	Tasks() []PipelineTask
}

// Runner executes tasks and pipelines
type Runner interface {
	RunTask(ctx context.Context, task Task, params map[string]string, workspaces map[string]string) (*TaskRun, error)
	RunPipeline(ctx context.Context, pipeline Pipeline, params map[string]string, workspaces map[string]string) (*PipelineRun, error)
}

// Catalog manages task discovery and retrieval
type Catalog interface {
	Search(query string) ([]TaskInfo, error)
	Get(name, version string) (Task, error)
	List() ([]TaskInfo, error)
	Install(source string) error
}

// TaskInfo provides task metadata for catalog listings
type TaskInfo struct {
	Name        string
	Version     string
	Description string
	Category    string
	Tags        []string
	MinPipeline string
	Platforms   []string
}
