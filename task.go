package main

import (
	"strings"
	"time"
)

// dateLayout is the format used to store and parse task due dates.
const dateLayout = "2006-01-02"

// Priority levels.
const (
	PriorityHigh = "high"
	PriorityMed  = "med"
	PriorityLow  = "low"
)

type Task struct {
	ID       int      `json:"id"`
	Text     string   `json:"text"`
	Done     bool     `json:"done"`
	DueDate  string   `json:"due_date,omitempty"`
	Priority string   `json:"priority,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

// Due returns the parsed due date and true if the task has one set.
func (t Task) Due() (time.Time, bool) {
	if t.DueDate == "" {
		return time.Time{}, false
	}
	d, err := time.Parse(dateLayout, t.DueDate)
	if err != nil {
		return time.Time{}, false
	}
	return d, true
}

// Overdue reports whether the task has a due date in the past and is not done.
func (t Task) Overdue() bool {
	if t.Done {
		return false
	}
	d, ok := t.Due()
	if !ok {
		return false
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
