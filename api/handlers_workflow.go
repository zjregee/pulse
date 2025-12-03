package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/zjregee/pulse/internal/workflow"
	"github.com/zjregee/pulse/internal/workflow/configuration"
)

// CreateWorkflowRequest represents the request to create a workflow
type CreateWorkflowRequest struct {
	Name        string                        `json:"name" binding:"required"`
	Description string                        `json:"description"`
	Config      *configuration.WorkflowConfig `json:"config"`
}

// WorkflowResponse represents a workflow in API responses
type WorkflowResponse struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	State       workflow.State `json:"state"`
	TaskCount   int            `json:"task_count"`
	StartedAt   interface{}    `json:"started_at,omitempty"`
	CompletedAt interface{}    `json:"completed_at,omitempty"`
}

// ExecuteWorkflowRequest represents the request to execute a workflow
type ExecuteWorkflowRequest struct {
	Async bool `json:"async"`
}

func (s *Server) handleHealth(c *gin.Context) {
	SuccessResponse(c, gin.H{
		"status": "healthy",
	})
}

func (s *Server) handleCreateWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, 400, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	var wf *workflow.Workflow
	var err error

	if req.Config != nil {
		// Create from config
		wf, err = req.Config.ToWorkflow()
		if err != nil {
			ErrorResponse(c, 400, fmt.Sprintf("Invalid workflow config: %v", err))
			return
		}
	} else {
		// Create empty workflow
		wf = workflow.NewWorkflow(workflow.WorkflowConfig{
			Name:        req.Name,
			Description: req.Description,
		})
	}

	if err := s.engine.Register(wf); err != nil {
		ErrorResponse(c, 500, fmt.Sprintf("Failed to register workflow: %v", err))
		return
	}

	CreatedResponse(c, toWorkflowResponse(wf))
}

func (s *Server) handleListWorkflows(c *gin.Context) {
	workflows := s.engine.List()

	responses := make([]WorkflowResponse, 0, len(workflows))
	for _, wf := range workflows {
		responses = append(responses, toWorkflowResponse(wf))
	}

	SuccessResponse(c, gin.H{
		"workflows": responses,
		"total":     len(responses),
	})
}

func (s *Server) handleGetWorkflow(c *gin.Context) {
	id := c.Param("id")

	wf, err := s.engine.Get(id)
	if err != nil {
		ErrorResponse(c, 404, fmt.Sprintf("Workflow not found: %v", err))
		return
	}

	SuccessResponse(c, toWorkflowResponse(wf))
}

func (s *Server) handleDeleteWorkflow(c *gin.Context) {
	id := c.Param("id")

	if err := s.engine.Unregister(id); err != nil {
		ErrorResponse(c, 400, fmt.Sprintf("Failed to delete workflow: %v", err))
		return
	}

	NoContentResponse(c)
}

func (s *Server) handleExecuteWorkflow(c *gin.Context) {
	id := c.Param("id")

	var req ExecuteWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Default to sync execution
		req.Async = false
	}

	if req.Async {
		if err := s.engine.ExecuteAsync(c.Request.Context(), id); err != nil {
			ErrorResponse(c, 500, fmt.Sprintf("Failed to execute workflow: %v", err))
			return
		}

		SuccessResponse(c, gin.H{
			"message":     "Workflow execution started",
			"workflow_id": id,
			"async":       true,
		})
	} else {
		if err := s.engine.Execute(c.Request.Context(), id); err != nil {
			ErrorResponse(c, 500, fmt.Sprintf("Failed to execute workflow: %v", err))
			return
		}

		wf, _ := s.engine.Get(id)
		SuccessResponse(c, gin.H{
			"message": "Workflow execution completed",
			"status":  wf.State(),
			"results": wf.Results(),
		})
	}
}

func (s *Server) handleGetWorkflowStatus(c *gin.Context) {
	id := c.Param("id")

	wf, err := s.engine.Get(id)
	if err != nil {
		ErrorResponse(c, 404, fmt.Sprintf("Workflow not found: %v", err))
		return
	}

	SuccessResponse(c, gin.H{
		"workflow_id": id,
		"state":       wf.State(),
	})
}

func (s *Server) handleGetWorkflowResults(c *gin.Context) {
	id := c.Param("id")

	wf, err := s.engine.Get(id)
	if err != nil {
		ErrorResponse(c, 404, fmt.Sprintf("Workflow not found: %v", err))
		return
	}

	results := wf.Results()
	SuccessResponse(c, gin.H{
		"workflow_id": id,
		"state":       wf.State(),
		"results":     results,
	})
}

func toWorkflowResponse(wf *workflow.Workflow) WorkflowResponse {
	resp := WorkflowResponse{
		ID:          wf.ID,
		Name:        wf.Name,
		Description: wf.Description,
		State:       wf.State(),
		TaskCount:   len(wf.Tasks),
	}

	return resp
}
