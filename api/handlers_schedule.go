package api

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zjregee/pulse/internal/scheduler"
)

// CreateScheduleRequest represents the request to create a schedule
type CreateScheduleRequest struct {
	WorkflowID     string                 `json:"workflow_id" binding:"required"`
	Name           string                 `json:"name" binding:"required"`
	CronExpr       string                 `json:"cron_expr" binding:"required"`
	Timezone       string                 `json:"timezone"`
	Enabled        bool                   `json:"enabled"`
	MaxRetries     int                    `json:"max_retries"`
	RetryInterval  int                    `json:"retry_interval"` // seconds
	RetryBackoff   float64                `json:"retry_backoff"`
	SkipOnFailure  bool                   `json:"skip_on_failure"`
	TimeoutSeconds int                    `json:"timeout_seconds"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// UpdateScheduleRequest represents the request to update a schedule
type UpdateScheduleRequest struct {
	Name           *string                `json:"name"`
	CronExpr       *string                `json:"cron_expr"`
	Timezone       *string                `json:"timezone"`
	Enabled        *bool                  `json:"enabled"`
	MaxRetries     *int                   `json:"max_retries"`
	RetryInterval  *int                   `json:"retry_interval"`
	RetryBackoff   *float64               `json:"retry_backoff"`
	SkipOnFailure  *bool                  `json:"skip_on_failure"`
	TimeoutSeconds *int                   `json:"timeout_seconds"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// ScheduleResponse represents a schedule in API responses
type ScheduleResponse struct {
	ID             string                 `json:"id"`
	WorkflowID     string                 `json:"workflow_id"`
	Name           string                 `json:"name"`
	CronExpr       string                 `json:"cron_expr"`
	Timezone       string                 `json:"timezone"`
	Enabled        bool                   `json:"enabled"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	LastRunAt      *time.Time             `json:"last_run_at,omitempty"`
	NextRunAt      *time.Time             `json:"next_run_at,omitempty"`
	MaxRetries     int                    `json:"max_retries"`
	RetryInterval  time.Duration          `json:"retry_interval"`
	RetryBackoff   float64                `json:"retry_backoff"`
	SkipOnFailure  bool                   `json:"skip_on_failure"`
	TimeoutSeconds int                    `json:"timeout_seconds"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

func (s *Server) handleCreateSchedule(c *gin.Context) {
	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, 400, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if req.Timezone == "" {
		req.Timezone = "UTC"
	}

	schedule := &scheduler.Schedule{
		WorkflowID:     req.WorkflowID,
		Name:           req.Name,
		CronExpr:       req.CronExpr,
		Timezone:       req.Timezone,
		Enabled:        req.Enabled,
		MaxRetries:     req.MaxRetries,
		RetryInterval:  time.Duration(req.RetryInterval) * time.Second,
		RetryBackoff:   req.RetryBackoff,
		SkipOnFailure:  req.SkipOnFailure,
		TimeoutSeconds: req.TimeoutSeconds,
		Metadata:       req.Metadata,
	}

	if err := s.scheduler.AddSchedule(schedule); err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to create schedule: %v", err))
		return
	}

	CreatedResponse(c, toScheduleResponse(schedule))
}

func (s *Server) handleListSchedules(c *gin.Context) {
	workflowID := c.Query("workflow_id")

	var schedules []*scheduler.Schedule
	var err error

	if workflowID != "" {
		schedules, err = scheduler.ListSchedulesByWorkflow(workflowID)
	} else {
		schedules, err = scheduler.ListSchedules()
	}

	if err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to list schedules: %v", err))
		return
	}

	responses := make([]ScheduleResponse, 0, len(schedules))
	for _, schedule := range schedules {
		responses = append(responses, toScheduleResponse(schedule))
	}

	SuccessResponse(c, gin.H{
		"schedules": responses,
		"total":     len(responses),
	})
}

func (s *Server) handleGetSchedule(c *gin.Context) {
	id := c.Param("id")

	schedule, err := scheduler.GetSchedule(id)
	if err != nil {
		ErrorResponse(c, 404, fmt.Sprintf("Schedule not found: %v", err))
		return
	}

	SuccessResponse(c, toScheduleResponse(schedule))
}

func (s *Server) handleUpdateSchedule(c *gin.Context) {
	id := c.Param("id")

	var req UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, 400, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	schedule, err := scheduler.GetSchedule(id)
	if err != nil {
		ErrorResponse(c, 404, fmt.Sprintf("Schedule not found: %v", err))
		return
	}

	// Apply updates
	if req.Name != nil {
		schedule.Name = *req.Name
	}
	if req.CronExpr != nil {
		schedule.CronExpr = *req.CronExpr
	}
	if req.Timezone != nil {
		schedule.Timezone = *req.Timezone
	}
	if req.Enabled != nil {
		schedule.Enabled = *req.Enabled
	}
	if req.MaxRetries != nil {
		schedule.MaxRetries = *req.MaxRetries
	}
	if req.RetryInterval != nil {
		schedule.RetryInterval = time.Duration(*req.RetryInterval) * time.Second
	}
	if req.RetryBackoff != nil {
		schedule.RetryBackoff = *req.RetryBackoff
	}
	if req.SkipOnFailure != nil {
		schedule.SkipOnFailure = *req.SkipOnFailure
	}
	if req.TimeoutSeconds != nil {
		schedule.TimeoutSeconds = *req.TimeoutSeconds
	}
	if req.Metadata != nil {
		schedule.Metadata = req.Metadata
	}

	if err := s.scheduler.UpdateSchedule(id, schedule); err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to update schedule: %v", err))
		return
	}

	SuccessResponse(c, toScheduleResponse(schedule))
}

func (s *Server) handleDeleteSchedule(c *gin.Context) {
	id := c.Param("id")

	if err := s.scheduler.RemoveSchedule(id); err != nil {
		ErrorResponse(c, 400, fmt.Sprintf("Failed to delete schedule: %v", err))
		return
	}

	NoContentResponse(c)
}

func (s *Server) handleEnableSchedule(c *gin.Context) {
	id := c.Param("id")

	if err := s.scheduler.EnableSchedule(id); err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to enable schedule: %v", err))
		return
	}

	schedule, _ := scheduler.GetSchedule(id)
	SuccessResponse(c, toScheduleResponse(schedule))
}

func (s *Server) handleDisableSchedule(c *gin.Context) {
	id := c.Param("id")

	if err := s.scheduler.DisableSchedule(id); err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to disable schedule: %v", err))
		return
	}

	schedule, _ := scheduler.GetSchedule(id)
	SuccessResponse(c, toScheduleResponse(schedule))
}

func (s *Server) handleTriggerSchedule(c *gin.Context) {
	id := c.Param("id")

	if err := s.scheduler.TriggerSchedule(id); err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to trigger schedule: %v", err))
		return
	}

	SuccessResponse(c, gin.H{
		"message":     "Schedule triggered successfully",
		"schedule_id": id,
	})
}

func toScheduleResponse(schedule *scheduler.Schedule) ScheduleResponse {
	return ScheduleResponse{
		ID:             schedule.ID,
		WorkflowID:     schedule.WorkflowID,
		Name:           schedule.Name,
		CronExpr:       schedule.CronExpr,
		Timezone:       schedule.Timezone,
		Enabled:        schedule.Enabled,
		CreatedAt:      schedule.CreatedAt,
		UpdatedAt:      schedule.UpdatedAt,
		LastRunAt:      schedule.LastRunAt,
		NextRunAt:      schedule.NextRunAt,
		MaxRetries:     schedule.MaxRetries,
		RetryInterval:  schedule.RetryInterval,
		RetryBackoff:   schedule.RetryBackoff,
		SkipOnFailure:  schedule.SkipOnFailure,
		TimeoutSeconds: schedule.TimeoutSeconds,
		Metadata:       schedule.Metadata,
	}
}
