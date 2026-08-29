package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// fieldBounds lists the inclusive bounds of the five cron fields, ordered
// minute, hour, day of month, month and day of week.
var fieldBounds = [5]struct{ min, max int }{
	{0, 59},
	{0, 23},
	{1, 31},
	{1, 12},
	{0, 6},
}

// Schedule is a parsed five-field cron expression. Each field is stored as a
// bit mask so membership tests stay constant time.
type Schedule struct {
	fields [5]uint64
	expr   string
}

// ParseSchedule parses a standard five-field cron expression. The supported
// syntax is the union of literals, ranges (a-b), steps (x/n and a-b/n) and
// comma-separated lists of those forms.
func ParseSchedule(expr string) (*Schedule, error) {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return nil, fmt.Errorf("want 5 fields, got %d", len(parts))
	}
	s := &Schedule{expr: strings.Join(parts, " ")}
	for i, part := range parts {
		mask, err := parseField(part, fieldBounds[i].min, fieldBounds[i].max)
		if err != nil {
			return nil, fmt.Errorf("field %d %q: %w", i+1, part, err)
		}
		s.fields[i] = mask
	}
	return s, nil
}

// parseField expands one comma-separated field into a bit mask.
func parseField(part string, min, max int) (uint64, error) {
	var mask uint64
	for _, item := range strings.Split(part, ",") {
		if item == "" {
			return 0, fmt.Errorf("empty list item")
		}
		span, step := item, 1
		if idx := strings.Index(item, "/"); idx >= 0 {
			span = item[:idx]
			n, err := strconv.Atoi(item[idx+1:])
			if err != nil || n < 1 {
				return 0, fmt.Errorf("bad step %q", item)
			}
			step = n
		}
		lo, hi := min, max
		if span != "*" {
			if idx := strings.Index(span, "-"); idx >= 0 {
				start, err := strconv.Atoi(span[:idx])
				if err != nil {
					return 0, fmt.Errorf("bad range %q", span)
				}
				end, err := strconv.Atoi(span[idx+1:])
				if err != nil {
					return 0, fmt.Errorf("bad range %q", span)
				}
				lo, hi = start, end
			} else {
				v, err := strconv.Atoi(span)
				if err != nil {
					return 0, fmt.Errorf("bad value %q", span)
				}
				lo, hi = v, v
			}
		}
		if lo < min || hi > max || lo > hi {
			return 0, fmt.Errorf("out of range %q", item)
		}
		for v := lo; v <= hi; v += step {
			mask |= 1 << uint(v)
		}
	}
	return mask, nil
}

// String returns the normalised expression the schedule was built from.
func (s *Schedule) String() string { return s.expr }

// Matches reports whether t falls on a scheduled minute.
func (s *Schedule) Matches(t time.Time) bool {
	if s.fields[0]&(uint64(1)<<uint(t.Minute())) == 0 {
		return false
	}
	if s.fields[1]&(uint64(1)<<uint(t.Hour())) == 0 {
		return false
	}
	if s.fields[2]&(uint64(1)<<uint(t.Day())) == 0 {
		return false
	}
	if s.fields[3]&(uint64(1)<<uint(int(t.Month()))) == 0 {
		return false
	}
	return s.fields[4]&(uint64(1)<<uint(int(t.Weekday()))) != 0
}

// Next returns the first matching minute strictly after t. The scan is bounded
// to five years, which covers expressions such as 29 2 31 2 * that never fire.
func (s *Schedule) Next(t time.Time) (time.Time, bool) {
	cur := t.Truncate(time.Minute).Add(time.Minute)
	limit := cur.AddDate(5, 0, 0)
	for cur.Before(limit) {
		if s.Matches(cur) {
			return cur, true
		}
		cur = cur.Add(time.Minute)
	}
	return time.Time{}, false
}

// NextN collects up to n run times following t, each one strictly after the
// previous result.
func (s *Schedule) NextN(t time.Time, n int) []time.Time {
	out := make([]time.Time, 0, n)
	for len(out) < n {
		next, ok := s.Next(t)
		if !ok {
			break
		}
		out = append(out, next)
		t = next
	}
	return out
}
