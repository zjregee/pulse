package scheduler

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/zjregee/pulse/internal/storage"
	"github.com/zjregee/pulse/internal/utils"
	"github.com/zjregee/pulse/internal/workflow"
)

const (
	scheduleRunsPrefix      = "schedules/runs/"
	scheduleRunsIndexPrefix = "schedules/runs/index/"
)

// ScheduleRun represents a single execution of a scheduled workflow
type ScheduleRun struct {
	ID          string                 `json:"id"`
	ScheduleID  string                 `json:"schedule_id"`
	WorkflowID  string                 `json:"workflow_id"`
	StartedAt   time.Time              `json:"started_at"`
	EndedAt     *time.Time             `json:"ended_at,omitempty"`
	Status      workflow.State         `json:"status"`
	Error       string                 `json:"error,omitempty"`
	RetryCount  int                    `json:"retry_count"`
	ScheduledAt time.Time              `json:"scheduled_at"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// SaveScheduleRun saves a schedule run to storage
func SaveScheduleRun(run *ScheduleRun) error {
	if run.ID == "" {
		run.ID = fmt.Sprintf("run-%s", utils.GenerateUUID())
	}

	data, err := json.Marshal(run)
	if err != nil {
		return fmt.Errorf("failed to marshal schedule run: %w", err)
	}

	key := []byte(scheduleRunsPrefix + run.ID)
	if err := storage.Put(key, data); err != nil {
		return fmt.Errorf("failed to save schedule run: %w", err)
	}

	// Update schedule index - use timestamp prefix for sorting
	timestamp := run.StartedAt.Unix()
	indexKey := []byte(fmt.Sprintf("%s%s/%d-%s", scheduleRunsIndexPrefix, run.ScheduleID, timestamp, run.ID))
	if err := storage.Put(indexKey, []byte(run.ID)); err != nil {
		return fmt.Errorf("failed to update schedule run index: %w", err)
	}

	return nil
}

// GetScheduleRun retrieves a schedule run by ID
func GetScheduleRun(runID string) (*ScheduleRun, error) {
	key := []byte(scheduleRunsPrefix + runID)
	data, err := storage.Get(key)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule run: %w", err)
	}

	if data == nil {
		return nil, fmt.Errorf("schedule run %s not found", runID)
	}

	var run ScheduleRun
	if err := json.Unmarshal(data, &run); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schedule run: %w", err)
	}

	return &run, nil
}

// ListScheduleRunsByScheduleID retrieves schedule runs for a specific schedule with limit
func ListScheduleRunsByScheduleID(scheduleID string, limit int) ([]*ScheduleRun, error) {
	prefix := []byte(scheduleRunsIndexPrefix + scheduleID + "/")
	results, err := storage.List(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedule runs: %w", err)
	}

	// Sort keys in reverse order (newest first)
	keys := make([]string, 0, len(results))
	for key := range results {
		keys = append(keys, key)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))

	// Apply limit
	if limit > 0 && len(keys) > limit {
		keys = keys[:limit]
	}

	runs := make([]*ScheduleRun, 0, len(keys))
	for _, key := range keys {
		runID := results[key]
		run, err := GetScheduleRun(string(runID))
		if err != nil {
			continue // Skip invalid entries
		}
		runs = append(runs, run)
	}

	return runs, nil
}

// ListAllScheduleRuns retrieves all schedule runs (for monitoring/stats)
func ListAllScheduleRuns() ([]*ScheduleRun, error) {
	results, err := storage.List([]byte(scheduleRunsPrefix))
	if err != nil {
		return nil, fmt.Errorf("failed to list all schedule runs: %w", err)
	}

	runs := make([]*ScheduleRun, 0, len(results))
	for key, data := range results {
		// Skip index entries
		if len(key) > len(scheduleRunsIndexPrefix) && key[:len(scheduleRunsIndexPrefix)] == scheduleRunsIndexPrefix {
			continue
		}

		var run ScheduleRun
		if err := json.Unmarshal(data, &run); err != nil {
			continue // Skip invalid entries
		}
		runs = append(runs, &run)
	}

	return runs, nil
}

// DeleteScheduleRun deletes a schedule run by ID
func DeleteScheduleRun(runID string) error {
	// Get the run first to update the index
	run, err := GetScheduleRun(runID)
	if err != nil {
		return err
	}

	// Delete the run
	key := []byte(scheduleRunsPrefix + runID)
	if err := storage.Delete(key); err != nil {
		return fmt.Errorf("failed to delete schedule run: %w", err)
	}

	// Delete the index entry
	timestamp := run.StartedAt.Unix()
	indexKey := []byte(fmt.Sprintf("%s%s/%d-%s", scheduleRunsIndexPrefix, run.ScheduleID, timestamp, runID))
	if err := storage.Delete(indexKey); err != nil {
		return fmt.Errorf("failed to delete schedule run index: %w", err)
	}

	return nil
}

// ListScheduleRuns retrieves recent schedule runs across all schedules with limit
func ListScheduleRuns(limit int) ([]*ScheduleRun, error) {
	results, err := storage.List([]byte(scheduleRunsPrefix))
	if err != nil {
		return nil, fmt.Errorf("failed to list schedule runs: %w", err)
	}

	runs := make([]*ScheduleRun, 0, len(results))
	for key, data := range results {
		// Skip index entries
		if len(key) > len(scheduleRunsIndexPrefix) && key[:len(scheduleRunsIndexPrefix)] == scheduleRunsIndexPrefix {
			continue
		}

		var run ScheduleRun
		if err := json.Unmarshal(data, &run); err != nil {
			continue // Skip invalid entries
		}
		runs = append(runs, &run)
	}

	// Sort by start time (newest first)
	sort.Slice(runs, func(i, j int) bool {
		return runs[i].StartedAt.After(runs[j].StartedAt)
	})

	// Apply limit
	if limit > 0 && len(runs) > limit {
		runs = runs[:limit]
	}

	return runs, nil
}

// DeleteScheduleRunsBySchedule deletes all runs for a specific schedule
func DeleteScheduleRunsBySchedule(scheduleID string) error {
	runs, err := ListScheduleRunsByScheduleID(scheduleID, 0) // Get all runs
	if err != nil {
		return err
	}

	for _, run := range runs {
		if err := DeleteScheduleRun(run.ID); err != nil {
			// Continue deleting even if one fails
			continue
		}
	}

	return nil
}
