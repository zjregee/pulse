package agent

import (
	"context"
	"time"
)

type State string

type AgentType string

const (
	TypeClaudeCode AgentType = "claude_code"
)

const (
	StateIdle     State = "idle"
	StateRunning  State = "running"
	StateFinished State = "finished"
	StateStopped  State = "stopped"
	StateFailed   State = "failed"
)

type Config struct {
	Name        string
	Description string
	Timeout     time.Duration
	Prompt      string
	WorkDir     string
	Env         []string
}

type Status struct {
	State     State
	StartedAt *time.Time
	StoppedAt *time.Time
	Error     error
}

type Agent interface {
	ID() string
	Config() Config
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Status() Status
	Done() <-chan struct{}
}
