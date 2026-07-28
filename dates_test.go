package main

import (
	"testing"
	"time"
)

func TestParseDueDate(t *testing.T) {
	today := startOfToday()

	cases := []struct {
		in   string
		want string
	}{
		{"2026-08-01", "2026-08-01"},
		{"today", today.Format(dateLayout)},
		{"tomorrow", today.AddDate(0, 0, 1).Format(dateLayout)},
		{"yesterday", today.AddDate(0, 0, -1).Format(dateLayout)},
		{"+3d", today.AddDate(0, 0, 3).Format(dateLayout)},
		{"+2w", today.AddDate(0, 0, 14).Format(dateLayout)},
		{"+5", today.AddDate(0, 0, 5).Format(dateLayout)},
	}
	for _, c := range cases {
		got, err := parseDueDate(c.in)
		if err != nil {
			t.Errorf("parseDueDate(%q) error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseDueDate(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseDueDateWeekday(t *testing.T) {
	got, err := parseDueDate("monday")
	if err != nil {
		t.Fatalf("parseDueDate(monday): %v", err)
	}
	d, err := time.Parse(dateLayout, got)
	if err != nil {
		t.Fatalf("result %q not a date: %v", got, err)
	}
	if d.Weekday() != time.Monday {
		t.Errorf("parseDueDate(monday) = %q, which is a %s", got, d.Weekday())
	}
	if d.Before(startOfToday()) {
		t.Errorf("parseDueDate(monday) = %q is in the past", got)
	}
}

func TestParseDueDateInvalid(t *testing.T) {
	if _, err := parseDueDate("not-a-date"); err == nil {
		t.Error("expected error for invalid date, got nil")
	}
}

func TestNormalizePriority(t *testing.T) {
	cases := map[string]string{
		"high": PriorityHigh, "h": PriorityHigh, "1": PriorityHigh,
		"med": PriorityMed, "medium": PriorityMed, "m": PriorityMed,
		"low": PriorityLow, "l": PriorityLow, "LOW": PriorityLow,
	}
	for in, want := range cases {
		got, err := normalizePriority(in)
		if err != nil {
			t.Errorf("normalizePriority(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("normalizePriority(%q) = %q, want %q", in, got, want)
		}
	}
	if _, err := normalizePriority("urgent"); err == nil {
		t.Error("expected error for invalid priority")
	}
}
