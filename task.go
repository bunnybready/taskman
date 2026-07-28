package main

import "time"

// dateLayout is the format used to store and parse task due dates.
const dateLayout = "2006-01-02"

type Task struct {
	ID      int    `json:"id"`
	Text    string `json:"text"`
	Done    bool   `json:"done"`
	DueDate string `json:"due_date,omitempty"`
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
	// Compare against the start of today so a task due today is not overdue.
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return d.Before(today)
}
