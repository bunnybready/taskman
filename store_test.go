package main

import (
	"path/filepath"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.json")
	s := NewStore(path)
	if err := s.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return s
}

func TestAddWithDueDate(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add("buy milk", "2026-08-01"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if len(s.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(s.Tasks))
	}
	if got := s.Tasks[0].DueDate; got != "2026-08-01" {
		t.Errorf("DueDate = %q, want 2026-08-01", got)
	}
}

func TestNextIDIsUniqueAfterDelete(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add("a", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("b", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("c", ""); err != nil {
		t.Fatal(err)
	}
	// IDs remaining should be 2 (b) and 3 (c) — no duplicate of 2.
	seen := map[int]bool{}
	for _, task := range s.Tasks {
		if seen[task.ID] {
			t.Fatalf("duplicate ID %d", task.ID)
		}
		seen[task.ID] = true
	}
}

func TestSetDue(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add("task", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.SetDue(1, "2026-09-15"); err != nil {
		t.Fatalf("SetDue: %v", err)
	}
	if got := s.Tasks[0].DueDate; got != "2026-09-15" {
		t.Errorf("DueDate = %q, want 2026-09-15", got)
	}
	// Clearing sets it back to empty.
	if err := s.SetDue(1, ""); err != nil {
		t.Fatalf("SetDue clear: %v", err)
	}
	if got := s.Tasks[0].DueDate; got != "" {
		t.Errorf("DueDate = %q, want empty after clear", got)
	}
	// Unknown ID is an error.
	if err := s.SetDue(99, "2026-09-15"); err == nil {
		t.Error("SetDue on unknown ID: expected error, got nil")
	}
}

func TestOverdue(t *testing.T) {
	yesterday := time.Now().AddDate(0, 0, -1).Format(dateLayout)
	tomorrow := time.Now().AddDate(0, 0, 1).Format(dateLayout)
	today := time.Now().Format(dateLayout)

	cases := []struct {
		name string
		task Task
		want bool
	}{
		{"past date not done", Task{DueDate: yesterday}, true},
		{"past date but done", Task{DueDate: yesterday, Done: true}, false},
		{"future date", Task{DueDate: tomorrow}, false},
		{"due today", Task{DueDate: today}, false},
		{"no due date", Task{}, false},
	}
	for _, c := range cases {
		if got := c.task.Overdue(); got != c.want {
			t.Errorf("%s: Overdue() = %v, want %v", c.name, got, c.want)
		}
	}
}
