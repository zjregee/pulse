package scheduler

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

var (
	cronParser = cron.NewParser(
		cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
	)
)

// validateCronExpr validates a cron expression
func validateCronExpr(expr string) error {
	_, err := cronParser.Parse(expr)
	if err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}
	return nil
}

// calculateNextRun calculates the next run time for a schedule
func calculateNextRun(schedule *Schedule, from time.Time) (time.Time, error) {
	cronSchedule, err := cronParser.Parse(schedule.CronExpr)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse cron expression: %w", err)
	}

	// Load timezone
	loc, err := time.LoadLocation(schedule.Timezone)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to load timezone: %w", err)
	}

	// Convert from time to schedule's timezone
	fromInTz := from.In(loc)

	// Get next run time
	nextRun := cronSchedule.Next(fromInTz)

	return nextRun, nil
}

// calculateNextRunFromNow calculates the next run time from now
func calculateNextRunFromNow(schedule *Schedule) (time.Time, error) {
	return calculateNextRun(schedule, time.Now())
}

// shouldRunNow checks if a schedule should run at the given time
func shouldRunNow(schedule *Schedule, checkTime time.Time) bool {
	if schedule.NextRunAt == nil {
		return false
	}

	// Allow a small grace period (1 second) for timing precision
	gracePeriod := 1 * time.Second
	return checkTime.After(schedule.NextRunAt.Add(-gracePeriod))
}

// getNextScheduledTime returns the next scheduled time for display purposes
func getNextScheduledTime(cronExpr string, timezone string, from time.Time) (time.Time, error) {
	cronSchedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return time.Time{}, err
	}

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}

	fromInTz := from.In(loc)
	return cronSchedule.Next(fromInTz), nil
}

// getNextNScheduledTimes returns the next N scheduled times
func getNextNScheduledTimes(cronExpr string, timezone string, n int) ([]time.Time, error) {
	if n <= 0 {
		return []time.Time{}, nil
	}

	cronSchedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return nil, err
	}

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, err
	}

	times := make([]time.Time, 0, n)
	current := time.Now().In(loc)

	for i := 0; i < n; i++ {
		next := cronSchedule.Next(current)
		times = append(times, next)
		current = next
	}

	return times, nil
}
