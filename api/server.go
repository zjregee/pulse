package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zjregee/pulse/internal/scheduler"
	"github.com/zjregee/pulse/internal/workflow"
)

type Server struct {
	engine    *workflow.Engine
	scheduler *scheduler.Scheduler
	router    *gin.Engine
	server    *http.Server
	config    ServerConfig
}

type ServerConfig struct {
	Port         int
	Host         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	EnableCORS   bool
	Debug        bool
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Port:         8080,
		Host:         "0.0.0.0",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		EnableCORS:   true,
		Debug:        false,
	}
}

func NewServer(engine *workflow.Engine, scheduler *scheduler.Scheduler, config ServerConfig) *Server {
	if !config.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	s := &Server{
		engine:    engine,
		scheduler: scheduler,
		router:    router,
		config:    config,
	}

	s.setupMiddleware()
	s.setupRoutes()

	s.server = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", config.Host, config.Port),
		Handler:      router,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
	}

	return s
}

func (s *Server) Start() error {
	log.Printf("Starting API server on %s:%d", s.config.Host, s.config.Port)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down API server...")
	return s.server.Shutdown(ctx)
}

func (s *Server) setupMiddleware() {
	s.router.Use(gin.Recovery())
	s.router.Use(LoggerMiddleware())
	s.router.Use(ErrorHandlerMiddleware())

	if s.config.EnableCORS {
		s.router.Use(CORSMiddleware())
	}
}

func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/health", s.handleHealth)

	// API v1
	v1 := s.router.Group("/api/v1")
	{
		// Workflows
		workflows := v1.Group("/workflows")
		{
			workflows.POST("", s.handleCreateWorkflow)
			workflows.GET("", s.handleListWorkflows)
			workflows.GET("/:id", s.handleGetWorkflow)
			workflows.DELETE("/:id", s.handleDeleteWorkflow)
			workflows.POST("/:id/execute", s.handleExecuteWorkflow)
			workflows.GET("/:id/status", s.handleGetWorkflowStatus)
			workflows.GET("/:id/results", s.handleGetWorkflowResults)
		}

		// Schedules
		schedules := v1.Group("/schedules")
		{
			schedules.POST("", s.handleCreateSchedule)
			schedules.GET("", s.handleListSchedules)
			schedules.GET("/:id", s.handleGetSchedule)
			schedules.PUT("/:id", s.handleUpdateSchedule)
			schedules.DELETE("/:id", s.handleDeleteSchedule)
			schedules.POST("/:id/enable", s.handleEnableSchedule)
			schedules.POST("/:id/disable", s.handleDisableSchedule)
			schedules.POST("/:id/trigger", s.handleTriggerSchedule)
		}

		// Runs
		runs := v1.Group("/runs")
		{
			runs.GET("", s.handleListRuns)
			runs.GET("/:id", s.handleGetRun)
			runs.GET("/schedule/:schedule_id", s.handleListRunsBySchedule)
		}

		// Metrics
		metrics := v1.Group("/metrics")
		{
			metrics.GET("", s.handleGetMetrics)
			metrics.GET("/schedule/:schedule_id", s.handleGetScheduleMetrics)
		}

		// System
		system := v1.Group("/system")
		{
			system.GET("/status", s.handleSystemStatus)
		}
	}
}
