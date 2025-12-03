package workflow

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type EventType string

const (
	EventWorkflowStarted   EventType = "workflow_started"
	EventWorkflowCompleted EventType = "workflow_completed"
	EventWorkflowFailed    EventType = "workflow_failed"
	EventTaskStarted       EventType = "task_started"
	EventTaskCompleted     EventType = "task_completed"
	EventTaskFailed        EventType = "task_failed"
)

type Event struct {
	WorkflowID string
	TaskID     string
	Type       EventType
	Timestamp  time.Time
	Message    string
	Error      error
}

type EventHandler func(Event)

type Engine struct {
	workflows map[string]*Workflow
	executor  *Executor
	mu        sync.RWMutex
	handlers  []EventHandler
}

func NewEngine() *Engine {
	return &Engine{
		workflows: make(map[string]*Workflow),
		executor:  NewExecutor(),
		handlers:  make([]EventHandler, 0),
	}
}

func (e *Engine) Register(workflow *Workflow) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.workflows[workflow.ID]; exists {
		return fmt.Errorf("workflow with ID %s already exists", workflow.ID)
	}

	e.workflows[workflow.ID] = workflow
	return nil
}

func (e *Engine) Unregister(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	workflow, exists := e.workflows[id]
	if !exists {
		return fmt.Errorf("workflow with ID %s not found", id)
	}

	if workflow.State() == StateRunning {
		return fmt.Errorf("cannot unregister running workflow")
	}

	delete(e.workflows, id)
	return nil
}

func (e *Engine) Get(id string) (*Workflow, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	workflow, exists := e.workflows[id]
	if !exists {
		return nil, fmt.Errorf("workflow with ID %s not found", id)
	}

	return workflow, nil
}

func (e *Engine) List() []*Workflow {
	e.mu.RLock()
	defer e.mu.RUnlock()

	workflows := make([]*Workflow, 0, len(e.workflows))
	for _, workflow := range e.workflows {
		workflows = append(workflows, workflow)
	}

	return workflows
}

func (e *Engine) Execute(ctx context.Context, id string) error {
	workflow, err := e.Get(id)
	if err != nil {
		return err
	}

	e.emitEvent(Event{
		WorkflowID: id,
		Type:       EventWorkflowStarted,
		Timestamp:  time.Now(),
		Message:    "Workflow execution started",
	})

	if err := e.executor.Execute(ctx, workflow); err != nil {
		e.emitEvent(Event{
			WorkflowID: id,
			Type:       EventWorkflowFailed,
			Timestamp:  time.Now(),
			Message:    "Workflow execution failed",
			Error:      err,
		})
		return err
	}

	e.emitEvent(Event{
		WorkflowID: id,
		Type:       EventWorkflowCompleted,
		Timestamp:  time.Now(),
		Message:    "Workflow execution completed",
	})

	return nil
}

func (e *Engine) ExecuteAsync(ctx context.Context, id string) error {
	workflow, err := e.Get(id)
	if err != nil {
		return err
	}

	if workflow.State() == StateRunning {
		return fmt.Errorf("workflow is already running")
	}

	go func() {
		e.emitEvent(Event{
			WorkflowID: id,
			Type:       EventWorkflowStarted,
			Timestamp:  time.Now(),
			Message:    "Workflow execution started (async)",
		})

		if err := e.executor.Execute(ctx, workflow); err != nil {
			e.emitEvent(Event{
				WorkflowID: id,
				Type:       EventWorkflowFailed,
				Timestamp:  time.Now(),
				Message:    "Workflow execution failed",
				Error:      err,
			})
			return
		}

		e.emitEvent(Event{
			WorkflowID: id,
			Type:       EventWorkflowCompleted,
			Timestamp:  time.Now(),
			Message:    "Workflow execution completed",
		})
	}()

	return nil
}

func (e *Engine) GetStatus() map[string]State {
	workflows := e.List()
	statuses := make(map[string]State)

	for _, workflow := range workflows {
		statuses[workflow.ID] = workflow.State()
	}

	return statuses
}

func (e *Engine) OnEvent(handler EventHandler) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.handlers = append(e.handlers, handler)
}

func (e *Engine) emitEvent(event Event) {
	e.mu.RLock()
	handlers := make([]EventHandler, len(e.handlers))
	copy(handlers, e.handlers)
	e.mu.RUnlock()

	for _, handler := range handlers {
		go handler(event)
	}
}
