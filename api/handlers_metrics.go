package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func (s *Server) handleGetMetrics(c *gin.Context) {
	metrics := s.scheduler.GetMetrics()
	summary := metrics.GetSummary()

	SuccessResponse(c, summary)
}

func (s *Server) handleGetScheduleMetrics(c *gin.Context) {
	scheduleID := c.Param("schedule_id")

	metrics := s.scheduler.GetMetrics()
	scheduleMetrics := metrics.GetScheduleMetrics(scheduleID)

	if scheduleMetrics == nil {
		ErrorResponse(c, 404, fmt.Sprintf("No metrics found for schedule: %s", scheduleID))
		return
	}

	SuccessResponse(c, scheduleMetrics)
}

func (s *Server) handleSystemStatus(c *gin.Context) {
	// Get scheduler status
	isRunning := s.scheduler.IsRunning()
	activeRuns := s.scheduler.GetActiveRuns()

	// Get workflow statuses
	workflowStatuses := s.engine.GetStatus()

	SuccessResponse(c, gin.H{
		"scheduler": gin.H{
			"running":     isRunning,
			"active_runs": len(activeRuns),
		},
		"workflows": gin.H{
			"total":    len(workflowStatuses),
			"statuses": workflowStatuses,
		},
	})
}
