package main

import (
	"strings"
	"time"
)

// Date/time storage layouts. A task's DueDate is stored either as a bare date
// or, when a time of day is set, as a date-and-time.
const (
	dateLayout     = "2006-01-02"
	dateTimeLayout = "2006-01-02 15:04"
)

// Priority levels.
const (
	PriorityHigh = "high"
	PriorityMed  = "med"
	PriorityLow  = "low"
)

// Repeat intervals.
const (
	RepeatDaily   = "daily"
	RepeatWeekly  = "weekly"
	RepeatMonthly = "monthly"
	RepeatYearly  = "yearly"
)

type Task struct {
	ID       int      `json:"id"`
	Text     string   `json:"text"`
	Done     bool     `json:"done"`
	DueDate  string   `json:"due_date,omitempty"`
	Priority string   `json:"priority,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	Repeat   string   `json:"repeat,omitempty"`
}

// Due returns the parsed due date/time and true if the task has one set.
func (t Task) Due() (time.Time, bool) {
	return parseStoredDue(t.DueDate)
}

// parseStoredDue parses a stored due value, accepting both the date-only and
// date-and-time layouts. Parsing happens in the local timezone so comparisons
// against time.Now() are consistent.
func parseStoredDue(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if d, err := time.ParseInLocation(dateTimeLayout, s, time.Local); err == nil {
		return d, true
	}
	if d, err := time.ParseInLocation(dateLayout, s, time.Local); err == nil {
		return d, true
	}
	return time.Time{}, false
}

// hasTime reports whether the due value includes a time of day.
func (t Task) hasTime() bool {
	_, err := time.ParseInLocation(dateTimeLayout, t.DueDate, time.Local)
	return err == nil
}

// Overdue reports whether the task is past due and not done. Date-only tasks
// are overdue once the day has passed; timed tasks once the moment has passed.
func (t Task) Overdue() bool {
	if t.Done {
		return false
	}
	d, ok := t.Due()
	if !ok {
		return false
	}
	if t.hasTime() {
		return d.Before(time.Now())
	}
	return d.Before(startOfToday())
}

// priorityRank orders priorities for sorting: high=0, med=1, low=2, none=3.
func (t Task) priorityRank() int {
	switch t.Priority {
	case PriorityHigh:
		return 0
	case PriorityMed:
		return 1
	case PriorityLow:
		return 2
	default:
		return 3
	}
}

// hasTag reports whether the task carries the given tag (case-insensitive).
func (t Task) hasTag(tag string) bool {
	for _, tg := range t.Tags {
		if strings.EqualFold(tg, tag) {
			return true
		}
	}
	return false
}

// nextDue returns the due value advanced by one repeat interval, preserving
// any time of day. It returns the unchanged value if the task has no repeat
// interval or no due date.
func (t Task) nextDue() string {
	d, ok := t.Due()
	if !ok {
		return t.DueDate
	}
	var nd time.Time
	switch t.Repeat {
	case RepeatDaily:
		nd = d.AddDate(0, 0, 1)
	case RepeatWeekly:
		nd = d.AddDate(0, 0, 7)
	case RepeatMonthly:
		nd = addMonthsClamped(d, 1)
	case RepeatYearly:
		nd = addMonthsClamped(d, 12)
	default:
		return t.DueDate
	}
	if t.hasTime() {
		return nd.Format(dateTimeLayout)
	}
	return nd.Format(dateLayout)
}

// rollForward advances the due value by the repeat interval at least once,
// then keeps advancing until it lies after now (after today, for date-only
// tasks). This way completing a task that is several intervals overdue
// doesn't leave it still overdue.
func (t Task) rollForward(now time.Time) string {
	cutoff := now
	if !t.hasTime() {
		cutoff = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	}
	for {
		next := t.nextDue()
		if next == t.DueDate {
			return next // no repeat interval to advance by
		}
		t.DueDate = next
		if d, _ := t.Due(); d.After(cutoff) {
			return next
		}
	}
}

// addMonthsClamped adds n months to t, clamping the day to the last day of
// the target month. time.AddDate would instead overflow (Jan 31 + 1 month =
// Mar 3), skipping a month entirely.
func addMonthsClamped(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, t.Hour(), t.Minute(), 0, 0, t.Location())
	lastDay := first.AddDate(0, 1, -1).Day()
	day := t.Day()
	if day > lastDay {
		day = lastDay
	}
	return first.AddDate(0, 0, day-1)
}
