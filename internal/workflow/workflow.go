package workflow

import (
	"fmt"
	"sync"
	"time"

	"github.com/zjregee/pulse/internal/agent"
	"github.com/zjregee/pulse/internal/utils"
)

type State string

const (
	StatePending   State = "pending"
	StateRunning   State = "running"
	StateCompleted State = "completed"
	StateFailed    State = "failed"
)

type AgentType string

const (
	AgentTypeClaudeCode AgentType = "claude-code"
)

type Task struct {
	ID        string
	DependsOn []string
	LoopCount int

	AgentType   AgentType
	AgentConfig agent.Config
	Model       string
	Prompt      string
	WorkDir     string
	Env         []string
	Metadata    map[string]interface{}
}

type LoopIteration struct {
	Iteration int
	StartedAt time.Time
	EndedAt   time.Time
	Error     error
	Output    interface{}
}

type TaskResult struct {
	TaskID     string
	State      State
	StartedAt  *time.Time
	EndedAt    *time.Time
	Error      error
	Output     interface{}
	Iterations []LoopIteration
}

type Workflow struct {
	ID          string
	Name        string
	Description string
	Tasks       map[string]*Task

	mu          sync.RWMutex
	state       State
	results     map[string]*TaskResult
	startedAt   *time.Time
	completedAt *time.Time
}

type WorkflowConfig struct {
	Name        string
	Description string
}

func NewWorkflow(cfg WorkflowConfig) *Workflow {
	wf := &Workflow{
		Name:        cfg.Name,
		Description: cfg.Description,
		Tasks:       make(map[string]*Task),
		results:     make(map[string]*TaskResult),
		state:       StatePending,
	}
	wf.ID = fmt.Sprintf("workflow-%s", utils.GenerateUUID())
	return wf
}

func (w *Workflow) AddTask(task *Task) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.state != StatePending {
		return fmt.Errorf("cannot add task to workflow in state %s", w.state)
	}

	if _, exists := w.Tasks[task.ID]; exists {
		return fmt.Errorf("task with ID %s already exists", task.ID)
	}

	w.Tasks[task.ID] = task
	return nil
}

func (w *Workflow) Validate() error {
	w.mu.RLock()
	defer w.mu.RUnlock()

	for _, task := range w.Tasks {
		if err := task.validate(); err != nil {
			return fmt.Errorf("task %s validation failed: %w", task.ID, err)
		}
	}

	for _, task := range w.Tasks {
		for _, depID := range task.DependsOn {
			if _, exists := w.Tasks[depID]; !exists {
				return fmt.Errorf("task %s depends on non-existent task %s", task.ID, depID)
			}
		}
	}

	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var hasCycle func(taskID string) bool
	hasCycle = func(taskID string) bool {
		visited[taskID] = true
		recStack[taskID] = true

		task := w.Tasks[taskID]
		for _, depID := range task.DependsOn {
			if !visited[depID] {
				if hasCycle(depID) {
					return true
				}
			} else if recStack[depID] {
				return true
			}
		}

		recStack[taskID] = false
		return false
	}

	for taskID := range w.Tasks {
		if !visited[taskID] {
			if hasCycle(taskID) {
				return fmt.Errorf("workflow contains cycle")
			}
		}
	}

	return nil
}

func (t *Task) validate() error {
	if t.ID == "" {
		return fmt.Errorf("task ID is required")
	}

	if t.AgentType == "" {
		return fmt.Errorf("agent type is required")
	}

	switch t.AgentType {
	case AgentTypeClaudeCode:
		if t.Prompt == "" {
			return fmt.Errorf("prompt is required for Claude Code agent")
		}
	default:
		return fmt.Errorf("unsupported agent type: %s", t.AgentType)
	}

	return nil
}

func (w *Workflow) State() State {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.state
}

func (w *Workflow) Results() map[string]*TaskResult {
	w.mu.RLock()
	defer w.mu.RUnlock()

	results := make(map[string]*TaskResult)
	for k, v := range w.results {
		results[k] = v
	}
	return results
}

func (w *Workflow) GetTaskResult(taskID string) (*TaskResult, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	result, exists := w.results[taskID]
	if !exists {
		return nil, fmt.Errorf("no result for task %s", taskID)
	}

	return result, nil
}
