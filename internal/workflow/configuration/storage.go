package configuration

import (
	"fmt"
	"strings"

	"github.com/zjregee/pulse/internal/storage"
)

const (
	workflowConfigPrefix = "configuration:workflow:"
)

func Load(name string) (*WorkflowConfig, error) {
	if name == "" {
		return nil, fmt.Errorf("workflow name cannot be empty")
	}

	key := []byte(workflowConfigPrefix + name)
	data, err := storage.Get(key)
	if err != nil {
		return nil, fmt.Errorf("failed to get configuration from KV store: %w", err)
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("workflow configuration not found: %s", name)
	}

	config, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse configuration: %w", err)
	}

	return config, nil
}

func LoadAll() (map[string]*WorkflowConfig, error) {
	prefix := []byte(workflowConfigPrefix)
	configs, err := storage.List(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to list configurations from KV store: %w", err)
	}

	result := make(map[string]*WorkflowConfig, len(configs))
	for key, data := range configs {
		name := strings.TrimPrefix(key, workflowConfigPrefix)

		config, err := parse(data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse configuration for %s: %w", name, err)
		}

		result[name] = config
	}

	return result, nil
}

func Save(name string, config *WorkflowConfig) error {
	if name == "" {
		return fmt.Errorf("workflow name cannot be empty")
	}

	data, err := marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %w", err)
	}

	key := []byte(workflowConfigPrefix + name)
	if err := storage.Put(key, data); err != nil {
		return fmt.Errorf("failed to save configuration to KV store: %w", err)
	}

	return nil
}

func Delete(name string) error {
	if name == "" {
		return fmt.Errorf("workflow name cannot be empty")
	}

	key := []byte(workflowConfigPrefix + name)
	if err := storage.Delete(key); err != nil {
		return fmt.Errorf("failed to delete configuration from KV store: %w", err)
	}

	return nil
}
