package scheduler

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/zjregee/pulse/internal/storage"
	"github.com/zjregee/pulse/internal/utils"
)

const (
	schedulesPrefix      = "schedules/"
	schedulesIndexPrefix = "schedules/index/workflow/"
)

// Schedule represents a scheduled workflow execution configuration
type Schedule struct {
	ID         string                 `json:"id"`
	WorkflowID string                 `json:"workflow_id"`
	Name       string                 `json:"name"`
	CronExpr   string                 `json:"cron_expr"`
	Timezone   string                 `json:"timezone"`
	Enabled    bool                   `json:"enabled"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
	LastRunAt  *time.Time             `json:"last_run_at,omitempty"`
	NextRunAt  *time.Time             `json:"next_run_at,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`

	// Retry configuration
	MaxRetries     int           `json:"max_retries"`
	RetryInterval  time.Duration `json:"retry_interval"`
	RetryBackoff   float64       `json:"retry_backoff"` // Exponential backoff multiplier
	SkipOnFailure  bool          `json:"skip_on_failure"`
	TimeoutSeconds int           `json:"timeout_seconds"`
}

// Validate validates the schedule configuration
func (s *Schedule) Validate() error {
	if s.WorkflowID == "" {
		return fmt.Errorf("workflow_id is required")
	}

	if s.Name == "" {
		return fmt.Errorf("name is required")
	}

	if s.CronExpr == "" {
		return fmt.Errorf("cron_expr is required")
	}

	if s.Timezone == "" {
		s.Timezone = "UTC"
	}

	// Validate timezone
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return fmt.Errorf("invalid timezone %s: %w", s.Timezone, err)
	}

	// Validate cron expression
	if err := validateCronExpr(s.CronExpr); err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}

	// Set default retry values
	if s.MaxRetries < 0 {
		s.MaxRetries = 0
	}
	if s.RetryInterval <= 0 {
		s.RetryInterval = 1 * time.Minute
	}
	if s.RetryBackoff <= 0 {
		s.RetryBackoff = 2.0
	}

	return nil
}

// SaveSchedule saves a schedule to storage
func SaveSchedule(schedule *Schedule) error {
	if schedule.ID == "" {
		schedule.ID = fmt.Sprintf("schedule-%s", utils.GenerateUUID())
	}

	now := time.Now()
	if schedule.CreatedAt.IsZero() {
		schedule.CreatedAt = now
	}
	schedule.UpdatedAt = now

	if err := schedule.Validate(); err != nil {
		return err
	}

	data, err := json.Marshal(schedule)
	if err != nil {
		return fmt.Errorf("failed to marshal schedule: %w", err)
	}

	key := []byte(schedulesPrefix + schedule.ID)
	if err := storage.Put(key, data); err != nil {
		return fmt.Errorf("failed to save schedule: %w", err)
	}

	// Update workflow index
	indexKey := []byte(schedulesIndexPrefix + schedule.WorkflowID + "/" + schedule.ID)
	if err := storage.Put(indexKey, []byte(schedule.ID)); err != nil {
		return fmt.Errorf("failed to update workflow index: %w", err)
	}

	return nil
}

// GetSchedule retrieves a schedule by ID
func GetSchedule(scheduleID string) (*Schedule, error) {
	key := []byte(schedulesPrefix + scheduleID)
	data, err := storage.Get(key)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	if data == nil {
		return nil, fmt.Errorf("schedule %s not found", scheduleID)
	}

	var schedule Schedule
	if err := json.Unmarshal(data, &schedule); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schedule: %w", err)
	}

	return &schedule, nil
}

// ListSchedules retrieves all schedules
func ListSchedules() ([]*Schedule, error) {
	results, err := storage.List([]byte(schedulesPrefix))
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}

	schedules := make([]*Schedule, 0, len(results))
	for key, data := range results {
		// Skip index entries
		if len(key) > len(schedulesIndexPrefix) && key[:len(schedulesIndexPrefix)] == schedulesIndexPrefix {
			continue
		}

		var schedule Schedule
		if err := json.Unmarshal(data, &schedule); err != nil {
			continue // Skip invalid entries
		}
		schedules = append(schedules, &schedule)
	}

	return schedules, nil
}

// ListSchedulesByWorkflow retrieves all schedules for a specific workflow
func ListSchedulesByWorkflow(workflowID string) ([]*Schedule, error) {
	prefix := []byte(schedulesIndexPrefix + workflowID + "/")
	results, err := storage.List(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules by workflow: %w", err)
	}

	schedules := make([]*Schedule, 0, len(results))
	for _, scheduleID := range results {
		schedule, err := GetSchedule(string(scheduleID))
		if err != nil {
			continue // Skip invalid entries
		}
		schedules = append(schedules, schedule)
	}

	return schedules, nil
}

// DeleteSchedule deletes a schedule by ID
func DeleteSchedule(scheduleID string) error {
	// Get the schedule first to update the index
	schedule, err := GetSchedule(scheduleID)
	if err != nil {
		return err
	}

	// Delete the schedule
	key := []byte(schedulesPrefix + scheduleID)
	if err := storage.Delete(key); err != nil {
		return fmt.Errorf("failed to delete schedule: %w", err)
	}

	// Delete the workflow index
	indexKey := []byte(schedulesIndexPrefix + schedule.WorkflowID + "/" + scheduleID)
	if err := storage.Delete(indexKey); err != nil {
		return fmt.Errorf("failed to delete workflow index: %w", err)
	}

	return nil
}

// UpdateSchedule updates an existing schedule
func UpdateSchedule(scheduleID string, updates *Schedule) error {
	// Get existing schedule
	existing, err := GetSchedule(scheduleID)
	if err != nil {
		return err
	}

	// Preserve ID and CreatedAt
	updates.ID = existing.ID
	updates.CreatedAt = existing.CreatedAt

	// If workflow ID changed, update indices
	if updates.WorkflowID != existing.WorkflowID {
		// Delete old index
		oldIndexKey := []byte(schedulesIndexPrefix + existing.WorkflowID + "/" + scheduleID)
		storage.Delete(oldIndexKey)
	}

	return SaveSchedule(updates)
}
