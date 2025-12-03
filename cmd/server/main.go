package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zjregee/pulse/api"
	"github.com/zjregee/pulse/internal/scheduler"
	"github.com/zjregee/pulse/internal/storage"
	"github.com/zjregee/pulse/internal/workflow"
)

func main() {
	// Parse command line flags
	port := flag.Int("port", 8080, "API server port")
	host := flag.String("host", "0.0.0.0", "API server host")
	debug := flag.Bool("debug", false, "Enable debug mode")
	flag.Parse()

	log.Println("Starting Pulse API Server...")

	// Create workflow engine
	engine := workflow.NewEngine()
	log.Println("Workflow engine initialized")

	// Create and start scheduler
	sched := scheduler.NewScheduler()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := sched.Start(ctx); err != nil {
		log.Fatalf("Failed to start scheduler: %v", err)
	}
	log.Println("Scheduler started")

	// Create API server
	serverConfig := api.ServerConfig{
		Port:         *port,
		Host:         *host,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		EnableCORS:   true,
		Debug:        *debug,
	}

	server := api.NewServer(engine, sched, serverConfig)

	// Start server in goroutine
	go func() {
		if err := server.Start(); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("API server started on http://%s:%d", *host, *port)
	log.Println("Health check: http://localhost:8080/health")
	log.Println("API docs: http://localhost:8080/api/v1")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// Stop scheduler
	if err := sched.Stop(); err != nil {
		log.Printf("Error stopping scheduler: %v", err)
	}

	// Shutdown API server
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error shutting down server: %v", err)
	}

	// Close database
	if err := storage.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
	}

	log.Println("Server stopped")
}
