package scheduler

import (
	"container/heap"
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/zjregee/pulse/internal/workflow"
)

// Scheduler manages scheduled workflow executions
type Scheduler struct {
	executor *workflow.Executor
	queue    *scheduleQueue
	mu       sync.RWMutex
	running  bool
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup

	// Tracking active runs
	activeRuns map[string]*ScheduleRun
	activeMu   sync.RWMutex

	// Metrics
	metrics *Metrics
}

// NewScheduler creates a new scheduler instance
func NewScheduler() *Scheduler {
	return &Scheduler{
		executor:   workflow.NewExecutor(),
		queue:      newScheduleQueue(),
		activeRuns: make(map[string]*ScheduleRun),
		metrics:    NewMetrics(),
	}
}

// Start starts the scheduler
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("scheduler is already running")
	}
	s.running = true
	s.ctx, s.cancel = context.WithCancel(ctx)
	s.mu.Unlock()

	// Load all enabled schedules from storage
	if err := s.loadSchedules(); err != nil {
		s.running = false
		return fmt.Errorf("failed to load schedules: %w", err)
	}

	// Start the main scheduler loop
	s.wg.Add(1)
	go s.run()

	log.Println("Scheduler started")
	return nil
}

// Stop stops the scheduler
func (s *Scheduler) Stop() error {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return fmt.Errorf("scheduler is not running")
	}
	s.mu.Unlock()

	// Cancel context to stop all operations
	s.cancel()

	// Wait for all goroutines to finish
	s.wg.Wait()

	s.mu.Lock()
	s.running = false
	s.mu.Unlock()

	log.Println("Scheduler stopped")
	return nil
}

// IsRunning returns whether the scheduler is running
func (s *Scheduler) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// loadSchedules loads all enabled schedules from storage
func (s *Scheduler) loadSchedules() error {
	schedules, err := ListSchedules()
	if err != nil {
		return err
	}

	for _, schedule := range schedules {
		if !schedule.Enabled {
			continue
		}

		// Calculate next run time if not set
		if schedule.NextRunAt == nil {
			nextRun, err := calculateNextRunFromNow(schedule)
			if err != nil {
				log.Printf("Failed to calculate next run for schedule %s: %v", schedule.ID, err)
				continue
			}
			schedule.NextRunAt = &nextRun
			SaveSchedule(schedule)
		}

		// Add to queue
		heap.Push(s.queue, &scheduleQueueItem{
			schedule: schedule,
			nextRun:  *schedule.NextRunAt,
		})
	}

	log.Printf("Loaded %d enabled schedules", s.queue.Len())
	return nil
}

// run is the main scheduler loop
func (s *Scheduler) run() {
	defer s.wg.Done()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case now := <-ticker.C:
			s.processSchedules(now)
		}
	}
}

// processSchedules processes all schedules that are due to run
func (s *Scheduler) processSchedules(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for s.queue.Len() > 0 {
		item := s.queue.Peek()
		if item == nil || now.Before(item.nextRun) {
			break
		}

		// Pop the item
		item = heap.Pop(s.queue).(*scheduleQueueItem)

		// Execute the schedule
		s.wg.Add(1)
		go s.executeSchedule(item.schedule)

		// Calculate next run time and re-add to queue
		nextRun, err := calculateNextRunFromNow(item.schedule)
		if err != nil {
			log.Printf("Failed to calculate next run for schedule %s: %v", item.schedule.ID, err)
			continue
		}

		item.schedule.NextRunAt = &nextRun
		SaveSchedule(item.schedule)

		item.nextRun = nextRun
		heap.Push(s.queue, item)
	}
}

// executeSchedule executes a schedule
func (s *Scheduler) executeSchedule(schedule *Schedule) {
	defer s.wg.Done()

	// Create schedule run
	run := &ScheduleRun{
		ScheduleID:  schedule.ID,
		WorkflowID:  schedule.WorkflowID,
		StartedAt:   time.Now(),
		ScheduledAt: *schedule.NextRunAt,
		Status:      workflow.StateRunning,
		RetryCount:  0,
	}

	if err := SaveScheduleRun(run); err != nil {
		log.Printf("Failed to save schedule run: %v", err)
		return
	}

	// Track active run
	s.activeMu.Lock()
	s.activeRuns[run.ID] = run
	s.activeMu.Unlock()

	defer func() {
		s.activeMu.Lock()
		delete(s.activeRuns, run.ID)
		s.activeMu.Unlock()
	}()

	// Execute with retry
	err := s.executeWithRetry(schedule, run)

	// Update run status
	now := time.Now()
	run.EndedAt = &now

	if err != nil {
		run.Status = workflow.StateFailed
		run.Error = err.Error()
		s.metrics.RecordFailure(schedule.ID)
	} else {
		run.Status = workflow.StateCompleted
		s.metrics.RecordSuccess(schedule.ID)
	}

	// Update last run time
	schedule.LastRunAt = &run.StartedAt
	SaveSchedule(schedule)

	// Save final run state
	SaveScheduleRun(run)

	// Record execution time
	duration := run.EndedAt.Sub(run.StartedAt)
	s.metrics.RecordExecution(schedule.ID, duration)

	log.Printf("Schedule %s (%s) completed with status %s", schedule.ID, schedule.Name, run.Status)
}

// executeWithRetry executes a workflow with retry logic
func (s *Scheduler) executeWithRetry(schedule *Schedule, run *ScheduleRun) error {
	maxRetries := schedule.MaxRetries
	retryInterval := schedule.RetryInterval
	backoff := schedule.RetryBackoff

	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Record retry
			s.metrics.RecordRetry(schedule.ID)

			// Wait before retry with exponential backoff
			waitDuration := time.Duration(float64(retryInterval) * pow(backoff, float64(attempt-1)))
			log.Printf("Retrying schedule %s (attempt %d/%d) after %v", schedule.ID, attempt, maxRetries, waitDuration)

			select {
			case <-s.ctx.Done():
				return s.ctx.Err()
			case <-time.After(waitDuration):
			}
		}

		run.RetryCount = attempt

		// Create workflow
		wf := workflow.NewWorkflow(workflow.WorkflowConfig{
			Name:        fmt.Sprintf("Scheduled: %s", schedule.Name),
			Description: fmt.Sprintf("Workflow for schedule %s", schedule.ID),
		})

		// Execute workflow with timeout
		executeCtx := s.ctx
		if schedule.TimeoutSeconds > 0 {
			var cancel context.CancelFunc
			executeCtx, cancel = context.WithTimeout(s.ctx, time.Duration(schedule.TimeoutSeconds)*time.Second)
			defer cancel()
		}

		err := s.executor.Execute(executeCtx, wf)
		if err == nil {
			return nil
		}

		lastErr = err
		log.Printf("Schedule %s execution failed (attempt %d/%d): %v", schedule.ID, attempt+1, maxRetries+1, err)

		// Update run with retry info
		SaveScheduleRun(run)
	}

	if schedule.SkipOnFailure {
		log.Printf("Schedule %s failed but configured to skip on failure", schedule.ID)
		return nil
	}

	return fmt.Errorf("failed after %d attempts: %w", maxRetries+1, lastErr)
}

// AddSchedule adds a new schedule
func (s *Scheduler) AddSchedule(schedule *Schedule) error {
	if err := SaveSchedule(schedule); err != nil {
		return err
	}

	if !schedule.Enabled {
		return nil
	}

	// Calculate next run time
	nextRun, err := calculateNextRunFromNow(schedule)
	if err != nil {
		return fmt.Errorf("failed to calculate next run: %w", err)
	}

	schedule.NextRunAt = &nextRun
	SaveSchedule(schedule)

	// Add to queue if scheduler is running
	s.mu.Lock()
	if s.running {
		heap.Push(s.queue, &scheduleQueueItem{
			schedule: schedule,
			nextRun:  nextRun,
		})
	}
	s.mu.Unlock()

	log.Printf("Added schedule %s (%s)", schedule.ID, schedule.Name)
	return nil
}

// RemoveSchedule removes a schedule
func (s *Scheduler) RemoveSchedule(scheduleID string) error {
	schedule, err := GetSchedule(scheduleID)
	if err != nil {
		return err
	}

	// Remove from queue
	s.mu.Lock()
	s.queue.Remove(schedule.ID)
	s.mu.Unlock()

	// Delete from storage
	if err := DeleteSchedule(scheduleID); err != nil {
		return err
	}

	log.Printf("Removed schedule %s", scheduleID)
	return nil
}

// UpdateSchedule updates a schedule
func (s *Scheduler) UpdateSchedule(scheduleID string, updates *Schedule) error {
	// Remove old schedule from queue
	s.mu.Lock()
	s.queue.Remove(scheduleID)
	s.mu.Unlock()

	// Update in storage
	if err := UpdateSchedule(scheduleID, updates); err != nil {
		return err
	}

	// Re-add if enabled
	if updates.Enabled {
		nextRun, err := calculateNextRunFromNow(updates)
		if err != nil {
			return fmt.Errorf("failed to calculate next run: %w", err)
		}

		updates.NextRunAt = &nextRun
		SaveSchedule(updates)

		s.mu.Lock()
		if s.running {
			heap.Push(s.queue, &scheduleQueueItem{
				schedule: updates,
				nextRun:  nextRun,
			})
		}
		s.mu.Unlock()
	}

	log.Printf("Updated schedule %s", scheduleID)
	return nil
}

// EnableSchedule enables a schedule
func (s *Scheduler) EnableSchedule(scheduleID string) error {
	schedule, err := GetSchedule(scheduleID)
	if err != nil {
		return err
	}

	if schedule.Enabled {
		return nil
	}

	schedule.Enabled = true
	return s.UpdateSchedule(scheduleID, schedule)
}

// DisableSchedule disables a schedule
func (s *Scheduler) DisableSchedule(scheduleID string) error {
	schedule, err := GetSchedule(scheduleID)
	if err != nil {
		return err
	}

	if !schedule.Enabled {
		return nil
	}

	schedule.Enabled = false

	// Remove from queue
	s.mu.Lock()
	s.queue.Remove(scheduleID)
	s.mu.Unlock()

	// Update in storage
	return UpdateSchedule(scheduleID, schedule)
}

// TriggerSchedule manually triggers a schedule
func (s *Scheduler) TriggerSchedule(scheduleID string) error {
	schedule, err := GetSchedule(scheduleID)
	if err != nil {
		return err
	}

	s.wg.Add(1)
	go s.executeSchedule(schedule)

	log.Printf("Manually triggered schedule %s", scheduleID)
	return nil
}

// GetActiveRuns returns currently running schedules
func (s *Scheduler) GetActiveRuns() []*ScheduleRun {
	s.activeMu.RLock()
	defer s.activeMu.RUnlock()

	runs := make([]*ScheduleRun, 0, len(s.activeRuns))
	for _, run := range s.activeRuns {
		runs = append(runs, run)
	}
	return runs
}

// GetMetrics returns scheduler metrics
func (s *Scheduler) GetMetrics() *Metrics {
	return s.metrics
}

// pow is a simple integer power function
func pow(base float64, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}
