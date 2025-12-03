package scheduler

import (
	"sync"
	"time"
)

// Metrics tracks scheduler performance metrics
type Metrics struct {
	mu sync.RWMutex

	// Per-schedule metrics
	scheduleMetrics map[string]*ScheduleMetrics

	// Global metrics
	TotalExecutions int64
	TotalSuccesses  int64
	TotalFailures   int64
	TotalRetries    int64
}

// ScheduleMetrics tracks metrics for a specific schedule
type ScheduleMetrics struct {
	ScheduleID    string
	Executions    int64
	Successes     int64
	Failures      int64
	Retries       int64
	LastSuccess   *time.Time
	LastFailure   *time.Time
	LastDuration  time.Duration
	AvgDuration   time.Duration
	MinDuration   time.Duration
	MaxDuration   time.Duration
	totalDuration time.Duration
}

// NewMetrics creates a new metrics instance
func NewMetrics() *Metrics {
	return &Metrics{
		scheduleMetrics: make(map[string]*ScheduleMetrics),
	}
}

// RecordExecution records a workflow execution
func (m *Metrics) RecordExecution(scheduleID string, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalExecutions++

	sm := m.getOrCreateScheduleMetrics(scheduleID)
	sm.Executions++
	sm.LastDuration = duration
	sm.totalDuration += duration
	sm.AvgDuration = time.Duration(int64(sm.totalDuration) / sm.Executions)

	if sm.MinDuration == 0 || duration < sm.MinDuration {
		sm.MinDuration = duration
	}
	if duration > sm.MaxDuration {
		sm.MaxDuration = duration
	}
}

// RecordSuccess records a successful execution
func (m *Metrics) RecordSuccess(scheduleID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalSuccesses++

	sm := m.getOrCreateScheduleMetrics(scheduleID)
	sm.Successes++
	now := time.Now()
	sm.LastSuccess = &now
}

// RecordFailure records a failed execution
func (m *Metrics) RecordFailure(scheduleID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalFailures++

	sm := m.getOrCreateScheduleMetrics(scheduleID)
	sm.Failures++
	now := time.Now()
	sm.LastFailure = &now
}

// RecordRetry records a retry attempt
func (m *Metrics) RecordRetry(scheduleID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalRetries++

	sm := m.getOrCreateScheduleMetrics(scheduleID)
	sm.Retries++
}

// GetScheduleMetrics returns metrics for a specific schedule
func (m *Metrics) GetScheduleMetrics(scheduleID string) *ScheduleMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sm, exists := m.scheduleMetrics[scheduleID]
	if !exists {
		return nil
	}

	// Return a copy
	copy := *sm
	return &copy
}

// GetAllScheduleMetrics returns all schedule metrics
func (m *Metrics) GetAllScheduleMetrics() map[string]*ScheduleMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*ScheduleMetrics)
	for id, sm := range m.scheduleMetrics {
		copy := *sm
		result[id] = &copy
	}
	return result
}

// GetSuccessRate returns the global success rate
func (m *Metrics) GetSuccessRate() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.TotalExecutions == 0 {
		return 0
	}
	return float64(m.TotalSuccesses) / float64(m.TotalExecutions)
}

// GetScheduleSuccessRate returns the success rate for a specific schedule
func (m *Metrics) GetScheduleSuccessRate(scheduleID string) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sm, exists := m.scheduleMetrics[scheduleID]
	if !exists || sm.Executions == 0 {
		return 0
	}
	return float64(sm.Successes) / float64(sm.Executions)
}

// Reset resets all metrics
func (m *Metrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalExecutions = 0
	m.TotalSuccesses = 0
	m.TotalFailures = 0
	m.TotalRetries = 0
	m.scheduleMetrics = make(map[string]*ScheduleMetrics)
}

// ResetScheduleMetrics resets metrics for a specific schedule
func (m *Metrics) ResetScheduleMetrics(scheduleID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.scheduleMetrics, scheduleID)
}

// getOrCreateScheduleMetrics gets or creates schedule metrics (not thread-safe, use within lock)
func (m *Metrics) getOrCreateScheduleMetrics(scheduleID string) *ScheduleMetrics {
	sm, exists := m.scheduleMetrics[scheduleID]
	if !exists {
		sm = &ScheduleMetrics{
			ScheduleID: scheduleID,
		}
		m.scheduleMetrics[scheduleID] = sm
	}
	return sm
}

// Summary returns a summary of all metrics
type MetricsSummary struct {
	Global          GlobalMetrics               `json:"global"`
	ScheduleMetrics map[string]*ScheduleMetrics `json:"schedule_metrics"`
}

type GlobalMetrics struct {
	TotalExecutions int64   `json:"total_executions"`
	TotalSuccesses  int64   `json:"total_successes"`
	TotalFailures   int64   `json:"total_failures"`
	TotalRetries    int64   `json:"total_retries"`
	SuccessRate     float64 `json:"success_rate"`
}

// GetSummary returns a complete metrics summary
func (m *Metrics) GetSummary() *MetricsSummary {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return &MetricsSummary{
		Global: GlobalMetrics{
			TotalExecutions: m.TotalExecutions,
			TotalSuccesses:  m.TotalSuccesses,
			TotalFailures:   m.TotalFailures,
			TotalRetries:    m.TotalRetries,
			SuccessRate:     m.GetSuccessRate(),
		},
		ScheduleMetrics: m.GetAllScheduleMetrics(),
	}
}
