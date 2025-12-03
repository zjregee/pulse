package workflow

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zjregee/pulse/internal/agent"
	"github.com/zjregee/pulse/internal/agent/providers/claude"
)

type Executor struct{}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) Execute(ctx context.Context, workflow *Workflow) error {
	if err := workflow.Validate(); err != nil {
		return fmt.Errorf("workflow validation failed: %w", err)
	}

	workflow.mu.Lock()
	workflow.state = StateRunning
	now := time.Now()
	workflow.startedAt = &now
	workflow.mu.Unlock()

	dag := NewDAG(workflow.Tasks)
	layers, err := dag.TopologicalSort()
	if err != nil {
		workflow.mu.Lock()
		workflow.state = StateFailed
		workflow.mu.Unlock()
		return fmt.Errorf("failed to sort tasks: %w", err)
	}

	for layerIdx, layer := range layers {
		if err := e.executeLayer(ctx, workflow, layer, layerIdx); err != nil {
			workflow.mu.Lock()
			workflow.state = StateFailed
			now := time.Now()
			workflow.completedAt = &now
			workflow.mu.Unlock()
			return fmt.Errorf("failed to execute layer %d: %w", layerIdx, err)
		}
	}

	workflow.mu.Lock()
	workflow.state = StateCompleted
	now = time.Now()
	workflow.completedAt = &now
	workflow.mu.Unlock()

	return nil
}

func (e *Executor) executeLayer(ctx context.Context, workflow *Workflow, taskIDs []string, layerIdx int) error {
	var wg sync.WaitGroup
	errCh := make(chan error, len(taskIDs))

	for _, taskID := range taskIDs {
		wg.Add(1)
		go func(tid string) {
			defer wg.Done()

			if err := e.executeTask(ctx, workflow, tid); err != nil {
				errCh <- fmt.Errorf("task %s failed: %w", tid, err)
			}
		}(taskID)
	}

	wg.Wait()
	close(errCh)

	var errs []error
	for err := range errCh {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return fmt.Errorf("layer %d failed with %d errors: %v", layerIdx, len(errs), errs)
	}

	return nil
}

func (e *Executor) executeTask(ctx context.Context, workflow *Workflow, taskID string) error {
	task := workflow.Tasks[taskID]

	result := &TaskResult{
		TaskID:     taskID,
		State:      StateRunning,
		Iterations: make([]LoopIteration, 0),
	}
	now := time.Now()
	result.StartedAt = &now

	workflow.mu.Lock()
	workflow.results[taskID] = result
	workflow.mu.Unlock()

	loopCount := task.LoopCount
	if loopCount <= 0 {
		loopCount = 1
	}

	var lastErr error
	allSucceeded := true
	for i := 0; i < loopCount; i++ {
		iterationStart := time.Now()
		iteration := LoopIteration{
			Iteration: i + 1,
			StartedAt: iterationStart,
		}

		ag, err := e.createAgentForTask(task, i+1)
		if err != nil {
			iteration.EndedAt = time.Now()
			iteration.Error = err
			result.Iterations = append(result.Iterations, iteration)
			lastErr = err

			result.State = StateFailed
			result.Error = fmt.Errorf("iteration %d: failed to create agent: %w", i+1, err)
			now = time.Now()
			result.EndedAt = &now
			return result.Error
		}

		if err := ag.Start(ctx); err != nil {
			iteration.EndedAt = time.Now()
			iteration.Error = err
			result.Iterations = append(result.Iterations, iteration)
			lastErr = err
			allSucceeded = false

			result.State = StateFailed
			result.Error = fmt.Errorf("iteration %d failed: %w", i+1, err)
			now = time.Now()
			result.EndedAt = &now
			return result.Error
		}

		if err := e.waitForAgent(ctx, ag); err != nil {
			iteration.EndedAt = time.Now()
			iteration.Error = err
			result.Iterations = append(result.Iterations, iteration)
			lastErr = err
			allSucceeded = false

			result.State = StateFailed
			result.Error = fmt.Errorf("iteration %d failed: %w", i+1, err)
			now = time.Now()
			result.EndedAt = &now
			return result.Error
		}

		if claudeAgent, ok := ag.(*claude.ClaudeCodeAgent); ok {
			if taskResult, err := claudeAgent.GetTaskResult(); err == nil {
				iteration.Output = taskResult
				result.Output = taskResult
			}
		}

		iteration.EndedAt = time.Now()
		result.Iterations = append(result.Iterations, iteration)
	}

	if allSucceeded {
		result.State = StateCompleted
	} else {
		result.State = StateFailed
		result.Error = lastErr
	}

	now = time.Now()
	result.EndedAt = &now

	return lastErr
}

func (e *Executor) createAgentForTask(task *Task, iteration int) (agent.Agent, error) {
	switch task.AgentType {
	case AgentTypeClaudeCode:
		cfg := task.AgentConfig

		cfg.Prompt = task.Prompt
		cfg.WorkDir = task.WorkDir
		cfg.Env = task.Env

		if cfg.Name == "" {
			cfg.Name = fmt.Sprintf("%s-iter-%d", task.ID, iteration)
		} else {
			cfg.Name = fmt.Sprintf("%s-iter-%d", cfg.Name, iteration)
		}

		return claude.NewClaudeCodeAgent(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported agent type: %s", task.AgentType)
	}
}

func (e *Executor) waitForAgent(ctx context.Context, ag agent.Agent) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ag.Done():
		status := ag.Status()
		if status.State == agent.StateFailed {
			return fmt.Errorf("agent failed: %v", status.Error)
		}
		return nil
	}
}
