package main

import (
	"testing"
	"time"
)

func TestStepMinutes(t *testing.T) {
	sched := mustParse(t, "*/20 * * * *")
	start := time.Date(2024, 3, 4, 8, 1, 0, 0, time.UTC)
	checkTimes(t, sched.NextN(start, 4), []string{
		"2024-03-04T08:20:00Z",
		"2024-03-04T08:40:00Z",
		"2024-03-04T09:00:00Z",
		"2024-03-04T09:20:00Z",
	})
}

func TestSteppedRange(t *testing.T) {
	sched := mustParse(t, "10-30/10 * * * *")
	start := time.Date(2024, 3, 4, 8, 0, 0, 0, time.UTC)
	checkTimes(t, sched.NextN(start, 3), []string{
		"2024-03-04T08:10:00Z",
		"2024-03-04T08:20:00Z",
		"2024-03-04T08:30:00Z",
	})
}
