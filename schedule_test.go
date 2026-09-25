package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func mustParse(t *testing.T, expr string) *Schedule {
	t.Helper()
	sched, err := ParseSchedule(expr)
	if err != nil {
		t.Fatalf("ParseSchedule(%q) returned %v", expr, err)
	}
	return sched
}

func checkTimes(t *testing.T, got []time.Time, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d run times, want %d", len(got), len(want))
	}
	for i := range want {
		if s := got[i].Format(time.RFC3339); s != want[i] {
			t.Errorf("run %d = %s, want %s", i, s, want[i])
		}
	}
}

func TestParseRejectsBadFields(t *testing.T) {
	exprs := []string{
		"", "* * * *", "* * * * * *",
		"60 * * * *", "* 24 * * *", "* * 0 * *",
		"* * * 13 *", "* * * * 7", "*/0 * * * *",
		"5-1 * * * *", "a * * * *",
	}
	for _, expr := range exprs {
		if _, err := ParseSchedule(expr); err == nil {
			t.Errorf("ParseSchedule(%q) accepted an invalid field", expr)
		}
	}
}

func TestNextQuarterHours(t *testing.T) {
	sched := mustParse(t, "0,15,30,45 * * * *")
	start := time.Date(2024, 3, 4, 8, 7, 0, 0, time.UTC)
	checkTimes(t, sched.NextN(start, 5), []string{
		"2024-03-04T08:15:00Z",
		"2024-03-04T08:30:00Z",
		"2024-03-04T08:45:00Z",
		"2024-03-04T09:00:00Z",
		"2024-03-04T09:15:00Z",
	})
}

func TestNextHonoursWeekdayRange(t *testing.T) {
	sched := mustParse(t, "30 9 * * 1-5")
	start := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	checkTimes(t, sched.NextN(start, 3), []string{
		"2024-03-04T09:30:00Z",
		"2024-03-05T09:30:00Z",
		"2024-03-06T09:30:00Z",
	})
}

func TestNextSkipsCurrentMinute(t *testing.T) {
	sched := mustParse(t, "* * * * *")
	start := time.Date(2024, 3, 4, 8, 7, 30, 0, time.UTC)
	got, ok := sched.Next(start)
	if !ok {
		t.Fatal("Next reported no match for an every-minute schedule")
	}
	want := time.Date(2024, 3, 4, 8, 8, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("Next = %s, want %s", got.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

func TestRunPrintsRequestedCount(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"0,15,30,45 * * * *", "--count", "3", "--from", "2024-03-04T08:07:00Z"}, strings.NewReader(""), &out)
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	lines := strings.Fields(strings.TrimSpace(out.String()))
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3", len(lines))
	}
	if lines[0] != "2024-03-04T08:15:00Z" {
		t.Errorf("first line = %s", lines[0])
	}
}

func TestRunReadsStdin(t *testing.T) {
	input := "0 2 * * *\n# archive window\n30 3 1 * *\n"
	var out bytes.Buffer
	err := run([]string{"-", "--count", "1", "--from", "2024-03-04T08:07:00Z"}, strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	lines := strings.Fields(strings.TrimSpace(out.String()))
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}
	if lines[0] != "2024-03-05T02:00:00Z" {
		t.Errorf("first line = %s", lines[0])
	}
	if lines[1] != "2024-04-01T03:30:00Z" {
		t.Errorf("second line = %s", lines[1])
	}
}
