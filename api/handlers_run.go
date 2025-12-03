package api

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zjregee/pulse/internal/scheduler"
	"github.com/zjregee/pulse/internal/workflow"
)

// RunResponse represents a schedule run in API responses
type RunResponse struct {
	ID          string         `json:"id"`
	ScheduleID  string         `json:"schedule_id"`
	WorkflowID  string         `json:"workflow_id"`
	Status      workflow.State `json:"status"`
	StartedAt   time.Time      `json:"started_at"`
	EndedAt     *time.Time     `json:"ended_at,omitempty"`
	ScheduledAt time.Time      `json:"scheduled_at"`
	RetryCount  int            `json:"retry_count"`
	Error       string         `json:"error,omitempty"`
	Duration    *int64         `json:"duration,omitempty"` // milliseconds
}

func (s *Server) handleListRuns(c *gin.Context) {
	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		fmt.Sscanf(limitStr, "%d", &limit)
	}

	runs, err := scheduler.ListScheduleRuns(limit)
	if err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to list runs: %v", err))
		return
	}

	responses := make([]RunResponse, 0, len(runs))
	for _, run := range runs {
		responses = append(responses, toRunResponse(run))
	}

	SuccessResponse(c, gin.H{
		"runs":  responses,
		"total": len(responses),
	})
}

func (s *Server) handleGetRun(c *gin.Context) {
	id := c.Param("id")

	run, err := scheduler.GetScheduleRun(id)
	if err != nil {
		ErrorResponse(c, 404, fmt.Sprintf("Run not found: %v", err))
		return
	}

	SuccessResponse(c, toRunResponse(run))
}

func (s *Server) handleListRunsBySchedule(c *gin.Context) {
	scheduleID := c.Param("schedule_id")

	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		fmt.Sscanf(limitStr, "%d", &limit)
	}

	runs, err := scheduler.ListScheduleRunsByScheduleID(scheduleID, limit)
	if err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to list runs: %v", err))
		return
	}

	responses := make([]RunResponse, 0, len(runs))
	for _, run := range runs {
		responses = append(responses, toRunResponse(run))
	}

	SuccessResponse(c, gin.H{
		"schedule_id": scheduleID,
		"runs":        responses,
		"total":       len(responses),
	})
}

func toRunResponse(run *scheduler.ScheduleRun) RunResponse {
	resp := RunResponse{
		ID:          run.ID,
		ScheduleID:  run.ScheduleID,
		WorkflowID:  run.WorkflowID,
		Status:      run.Status,
		StartedAt:   run.StartedAt,
		EndedAt:     run.EndedAt,
		ScheduledAt: run.ScheduledAt,
		RetryCount:  run.RetryCount,
		Error:       run.Error,
	}

	if run.EndedAt != nil {
		duration := run.EndedAt.Sub(run.StartedAt).Milliseconds()
		resp.Duration = &duration
	}

	return resp
}
