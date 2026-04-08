package api

import (
	"fmt"
	"time"

	"Sprint-Thirthteen-Final/pkg/datab"
)

// checkDate validates and adjusts the task date according to the repeat rule
func checkDate(task *datab.Task, now time.Time) error {
	// Handle "today" keyword
	if task.Date == "today" {
		task.Date = now.Format(DateFormat)
	}

	// If date is empty, use today's date
	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	// Validate date format
	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	// Normalize now to start of day for date-only comparison
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	// If repeat rule is specified
	if task.Repeat != "" {
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("invalid repeat rule: %w", err)
		}

		// If today is after the task date, use next date
		if afterNow(nowDate, t) {
			task.Date = nextDate
		}
		return nil
	}

	// If no repeat rule and today is after the task date, use today's date
	if afterNow(nowDate, t) {
		task.Date = now.Format(DateFormat)
	}

	return nil
}
