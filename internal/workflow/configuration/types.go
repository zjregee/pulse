package configuration

import (
	"fmt"

	"github.com/zjregee/pulse/internal/workflow"
)

type WorkflowConfig struct {
	Defaults DefaultConfig `yaml:"defaults"`
	Tasks    []TaskConfig  `yaml:"tasks"`
}

type DefaultConfig struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Env         []string `yaml:"env"`
}

type TaskConfig struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	AgentType   string   `yaml:"agent_type"`
	Prompt      string   `yaml:"prompt"`
	PromptPath  string   `yaml:"prompt_path"`
	WorkDir     string   `yaml:"work_dir"`
	Env         []string `yaml:"env"`
	DependsOn   []string `yaml:"depends_on"`
	LoopCount   int      `yaml:"loop_count"`
}

func (wc *WorkflowConfig) ToWorkflow() (*workflow.Workflow, error) {
	if err := wc.Validate(); err != nil {
		return nil, fmt.Errorf("invalid workflow configuration: %w", err)
	}

	wf := workflow.NewWorkflow(workflow.WorkflowConfig{
		Name:        wc.Defaults.Name,
		Description: wc.Defaults.Description,
	})

	for _, taskCfg := range wc.Tasks {
		task, err := taskCfg.ToTask(wc.Defaults.Env)
		if err != nil {
			return nil, fmt.Errorf("failed to convert task %s: %w", taskCfg.Name, err)
		}
		if err := wf.AddTask(task); err != nil {
			return nil, fmt.Errorf("failed to add task %s: %w", taskCfg.Name, err)
		}
	}

	if err := wf.Validate(); err != nil {
		return nil, fmt.Errorf("workflow validation failed: %w", err)
	}

	return wf, nil
}

func (tc *TaskConfig) ToTask(defaultEnv []string) (*workflow.Task, error) {
	if tc.Name == "" {
		return nil, fmt.Errorf("task name is required")
	}

	if tc.AgentType == "" {
		return nil, fmt.Errorf("agent_type is required for task %s", tc.Name)
	}

	env := make([]string, 0, len(defaultEnv)+len(tc.Env))
	env = append(env, defaultEnv...)
	env = append(env, tc.Env...)

	var agentType workflow.AgentType
	switch tc.AgentType {
	case "claude-code", "claude_code":
		agentType = workflow.AgentTypeClaudeCode
	default:
		return nil, fmt.Errorf("unsupported agent type: %s", tc.AgentType)
	}

	task := &workflow.Task{
		ID:        tc.Name,
		DependsOn: tc.DependsOn,
		LoopCount: tc.LoopCount,
		AgentType: agentType,
		Prompt:    tc.Prompt,
		WorkDir:   tc.WorkDir,
		Env:       env,
		Metadata:  make(map[string]interface{}),
	}

	task.Metadata["description"] = tc.Description
	task.Metadata["prompt_path"] = tc.PromptPath

	if task.LoopCount <= 0 {
		task.LoopCount = 1
	}

	return task, nil
}

func (wc *WorkflowConfig) Validate() error {
	if wc.Defaults.Name == "" {
		return fmt.Errorf("workflow name is required")
	}

	if len(wc.Tasks) == 0 {
		return fmt.Errorf("at least one task is required")
	}

	taskNames := make(map[string]bool)
	for _, task := range wc.Tasks {
		if taskNames[task.Name] {
			return fmt.Errorf("duplicate task name: %s", task.Name)
		}
		taskNames[task.Name] = true
	}

	for _, task := range wc.Tasks {
		if err := task.Validate(); err != nil {
			return fmt.Errorf("task %s validation failed: %w", task.Name, err)
		}
	}

	for _, task := range wc.Tasks {
		for _, dep := range task.DependsOn {
			if !taskNames[dep] {
				return fmt.Errorf("task %s depends on non-existent task: %s", task.Name, dep)
			}
		}
	}

	return nil
}

func (tc *TaskConfig) Validate() error {
	if tc.Name == "" {
		return fmt.Errorf("task name is required")
	}

	if tc.AgentType == "" {
		return fmt.Errorf("agent_type is required")
	}

	if tc.Prompt == "" && tc.PromptPath == "" {
		return fmt.Errorf("either prompt or prompt_path must be specified")
	}

	if tc.Prompt != "" && tc.PromptPath != "" {
		return fmt.Errorf("cannot specify both prompt and prompt_path")
	}

	return nil
}
