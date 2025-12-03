package claude

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/zjregee/pulse/internal/agent"
)

func init() {
	agent.RegisterFactory(agent.TypeClaudeCode, func(cfg agent.Config) agent.Agent {
		return NewClaudeCodeAgent(cfg)
	})
}

type ClaudeCodeAgent struct {
	mu     sync.RWMutex
	id     string
	config agent.Config
	status agent.Status

	cmd      *exec.Cmd
	cancel   context.CancelFunc
	output   bytes.Buffer
	errorOut bytes.Buffer
	exitCode int
	doneCh   chan struct{}
}

type TaskResult struct {
	Success   bool
	Output    string
	Error     string
	ExitCode  int
	Duration  time.Duration
	StartedAt time.Time
	EndedAt   time.Time
}

func NewClaudeCodeAgent(cfg agent.Config) *ClaudeCodeAgent {
	if cfg.WorkDir == "" {
		cfg.WorkDir = "."
	}

	envMap := make(map[string]string)
	for _, env := range os.Environ() {
		key, value, _ := agent.ParseEnvVar(env)
		envMap[key] = value
	}
	for _, env := range cfg.Env {
		key, value, _ := agent.ParseEnvVar(env)
		envMap[key] = value
	}

	mergedEnv := make([]string, 0, len(envMap))
	for key, value := range envMap {
		mergedEnv = append(mergedEnv, key+"="+value)
	}
	cfg.Env = mergedEnv

	return &ClaudeCodeAgent{
		id:     agent.GenerateAgentID(),
		config: cfg,
		doneCh: make(chan struct{}),
		status: agent.Status{
			State: agent.StateIdle,
		},
	}
}

func (c *ClaudeCodeAgent) ID() string {
	return c.id
}

func (c *ClaudeCodeAgent) Config() agent.Config {
	return c.config
}

func (c *ClaudeCodeAgent) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.status.State == agent.StateRunning {
		return fmt.Errorf("agent is already running")
	}

	var taskCtx context.Context
	var cancel context.CancelFunc
	if c.config.Timeout > 0 {
		taskCtx, cancel = context.WithTimeout(ctx, c.config.Timeout)
	} else {
		taskCtx, cancel = context.WithCancel(ctx)
	}
	c.cancel = cancel

	args := []string{
		"-p", c.config.Prompt,
		"--dangerously-skip-permissions",
	}

	c.cmd = exec.CommandContext(taskCtx, "claude", args...)
	c.cmd.Dir = c.config.WorkDir
	c.cmd.Env = c.config.Env
	c.cmd.Stdin = nil

	c.cmd.Stdout = &c.output
	c.cmd.Stderr = &c.errorOut

	if err := c.cmd.Start(); err != nil {
		c.status.State = agent.StateFailed
		c.status.Error = err
		return fmt.Errorf("failed to start claude code: %w", err)
	}

	now := time.Now()
	c.status.State = agent.StateRunning
	c.status.StartedAt = &now
	c.status.StoppedAt = nil
	c.status.Error = nil

	go c.monitor()

	return nil
}

func (c *ClaudeCodeAgent) Stop(ctx context.Context) error {
	c.mu.Lock()

	if c.status.State != agent.StateRunning {
		c.mu.Unlock()
		return fmt.Errorf("agent is not running")
	}

	if c.cancel != nil {
		c.cancel()
	}

	process := c.cmd.Process
	c.mu.Unlock()

	select {
	case <-ctx.Done():
		if process != nil {
			if err := process.Kill(); err != nil {
				return fmt.Errorf("failed to kill process: %w", err)
			}
		}
		<-c.doneCh
		return fmt.Errorf("stop timeout, process killed")
	case <-c.doneCh:
		return nil
	}
}

func (c *ClaudeCodeAgent) Status() agent.Status {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status := c.status
	if status.StartedAt != nil {
		t := *status.StartedAt
		status.StartedAt = &t
	}
	if status.StoppedAt != nil {
		t := *status.StoppedAt
		status.StoppedAt = &t
	}

	return status
}

func (c *ClaudeCodeAgent) GetTaskResult() (*TaskResult, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.status.State == agent.StateRunning {
		return nil, fmt.Errorf("task is still running")
	}

	result := &TaskResult{
		Success:  c.status.State == agent.StateStopped && c.exitCode == 0,
		Output:   c.output.String(),
		Error:    c.errorOut.String(),
		ExitCode: c.exitCode,
	}

	if c.status.StartedAt != nil {
		result.StartedAt = *c.status.StartedAt
	}

	if c.status.StoppedAt != nil {
		result.EndedAt = *c.status.StoppedAt
		if c.status.StartedAt != nil {
			result.Duration = c.status.StoppedAt.Sub(*c.status.StartedAt)
		}
	}

	return result, nil
}

func (c *ClaudeCodeAgent) Done() <-chan struct{} {
	return c.doneCh
}

func (c *ClaudeCodeAgent) monitor() {
	defer close(c.doneCh)
	defer func() {
		if c.cancel != nil {
			c.cancel()
		}
	}()

	if c.cmd == nil {
		return
	}
	err := c.cmd.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	c.status.StoppedAt = &now

	if c.cmd.ProcessState != nil {
		c.exitCode = c.cmd.ProcessState.ExitCode()
	}

	if err != nil {
		if c.status.State == agent.StateRunning {
			c.status.State = agent.StateFailed
			c.status.Error = err
		}
	} else {
		c.status.State = agent.StateStopped
	}
}
