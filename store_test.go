package main

import (
	"os"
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
	if err := s.Add("buy milk", "2026-08-01", "", nil, ""); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if len(s.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(s.Tasks))
	}
	if got := s.Tasks[0].DueDate; got != "2026-08-01" {
		t.Errorf("DueDate = %q, want 2026-08-01", got)
	}
}

func TestAddWithPriorityAndTags(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add("ship", "", PriorityHigh, []string{"work", "urgent"}, ""); err != nil {
		t.Fatalf("Add: %v", err)
	}
	got := s.Tasks[0]
	if got.Priority != PriorityHigh {
		t.Errorf("Priority = %q, want high", got.Priority)
	}
	if !got.hasTag("work") || !got.hasTag("URGENT") { // hasTag is case-insensitive
		t.Errorf("tags = %v, want work+urgent", got.Tags)
	}
}

func TestNextIDIsUniqueAfterDelete(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "a")
	mustAdd(t, s, "b")
	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}
	mustAdd(t, s, "c")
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
	mustAdd(t, s, "task")
	if err := s.SetDue(1, "2026-09-15"); err != nil {
		t.Fatalf("SetDue: %v", err)
	}
	if got := s.Tasks[0].DueDate; got != "2026-09-15" {
		t.Errorf("DueDate = %q, want 2026-09-15", got)
	}
	if err := s.SetDue(1, ""); err != nil {
		t.Fatalf("SetDue clear: %v", err)
	}
	if got := s.Tasks[0].DueDate; got != "" {
		t.Errorf("DueDate = %q, want empty after clear", got)
	}
	if err := s.SetDue(99, "2026-09-15"); err == nil {
		t.Error("SetDue on unknown ID: expected error, got nil")
	}
}

func TestEditReopenAndClearDone(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "old text")
	if err := s.Edit(1, "new text"); err != nil {
		t.Fatalf("Edit: %v", err)
	}
	if s.Tasks[0].Text != "new text" {
		t.Errorf("Text = %q, want new text", s.Tasks[0].Text)
	}

	if _, err := s.Complete(1); err != nil {
		t.Fatal(err)
	}
	if !s.Tasks[0].Done {
		t.Fatal("task should be done")
	}
	if err := s.Reopen(1); err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	if s.Tasks[0].Done {
		t.Error("task should be reopened")
	}

	mustAdd(t, s, "second")
	if _, err := s.Complete(1); err != nil {
		t.Fatal(err)
	}
	removed, err := s.ClearDone()
	if err != nil {
		t.Fatalf("ClearDone: %v", err)
	}
	if removed != 1 {
		t.Errorf("removed = %d, want 1", removed)
	}
	if len(s.Tasks) != 1 || s.Tasks[0].Text != "second" {
		t.Errorf("remaining tasks = %v, want just 'second'", s.Tasks)
	}
}

func TestUpdateTags(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add("t", "", "", []string{"work"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateTags(1, []string{"home", "work"}, []string{"work"}); err != nil {
		t.Fatalf("UpdateTags: %v", err)
	}
	got := s.Tasks[0]
	// "work" was removed then re-added; "home" added; no duplicates.
	if !got.hasTag("home") || !got.hasTag("work") {
		t.Errorf("tags = %v, want home+work", got.Tags)
	}
	if len(got.Tags) != 2 {
		t.Errorf("tags = %v, want exactly 2", got.Tags)
	}
}

func TestSetPriority(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "task")
	if err := s.SetPriority(1, PriorityLow); err != nil {
		t.Fatalf("SetPriority: %v", err)
	}
	if s.Tasks[0].Priority != PriorityLow {
		t.Errorf("Priority = %q, want low", s.Tasks[0].Priority)
	}
	if err := s.SetPriority(1, ""); err != nil {
		t.Fatal(err)
	}
	if s.Tasks[0].Priority != "" {
		t.Errorf("Priority = %q, want empty after clear", s.Tasks[0].Priority)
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

func TestCompleteRecurringReschedules(t *testing.T) {
	s := newTestStore(t)
	due := startOfToday().AddDate(0, 0, 3)
	if err := s.Add("standup", due.Format(dateLayout), "", nil, RepeatWeekly); err != nil {
		t.Fatal(err)
	}
	rescheduled, err := s.Complete(1)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if !rescheduled {
		t.Fatal("expected recurring task to reschedule, not complete")
	}
	if s.Tasks[0].Done {
		t.Error("recurring task should stay pending")
	}
	if got, want := s.Tasks[0].DueDate, due.AddDate(0, 0, 7).Format(dateLayout); got != want {
		t.Errorf("DueDate = %q, want %s (one week later)", got, want)
	}
}

func TestRollForwardSkipsPastOccurrences(t *testing.T) {
	now := time.Date(2026, 8, 10, 15, 0, 0, 0, time.Local) // a Monday
	cases := []struct {
		due, repeat, want string
	}{
		{"2026-08-12", RepeatWeekly, "2026-08-19"},            // not yet due: one step
		{"2026-08-10", RepeatDaily, "2026-08-11"},             // due today: tomorrow
		{"2026-08-05", RepeatDaily, "2026-08-11"},             // 5 days late: tomorrow
		{"2026-07-20", RepeatWeekly, "2026-08-17"},            // 3 weeks late
		{"2026-08-10 09:00", RepeatDaily, "2026-08-11 09:00"}, // earlier today
		{"2026-08-01 18:00", RepeatDaily, "2026-08-10 18:00"}, // later today still counts
		{"2026-01-31", RepeatMonthly, "2026-08-28"},           // clamps along the way
	}
	for _, c := range cases {
		task := Task{DueDate: c.due, Repeat: c.repeat}
		if got := task.rollForward(now); got != c.want {
			t.Errorf("rollForward(%s, %s) = %q, want %q", c.due, c.repeat, got, c.want)
		}
	}
}

func TestRollForwardWithUnknownRepeatStops(t *testing.T) {
	task := Task{DueDate: "2020-01-01", Repeat: "fortnightly"}
	if got := task.rollForward(time.Now()); got != "2020-01-01" {
		t.Errorf("rollForward = %q, want unchanged", got)
	}
}

func TestIDsStableAfterDeleteAndClearDone(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "a")
	mustAdd(t, s, "b")
	mustAdd(t, s, "c")
	mustAdd(t, s, "d")
	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Complete(2); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClearDone(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		id   int
		text string
	}{{3, "c"}, {4, "d"}} {
		i, err := s.Find(want.id)
		if err != nil || s.Tasks[i].Text != want.text {
			t.Errorf("task %d should still be %q", want.id, want.text)
		}
	}
}

func TestCompleteRecurringWithoutDueJustCompletes(t *testing.T) {
	s := newTestStore(t)
	// Repeat set but no due date: nothing to advance, so it completes.
	if err := s.Add("x", "", "", nil, RepeatWeekly); err != nil {
		t.Fatal(err)
	}
	rescheduled, err := s.Complete(1)
	if err != nil {
		t.Fatal(err)
	}
	if rescheduled || !s.Tasks[0].Done {
		t.Error("task without a due date should just complete")
	}
}

func TestNextDueClampsToMonthEnd(t *testing.T) {
	cases := []struct {
		due, repeat, want string
	}{
		{"2027-01-31", RepeatMonthly, "2027-02-28"},
		{"2028-01-31", RepeatMonthly, "2028-02-29"}, // leap year
		{"2027-03-31", RepeatMonthly, "2027-04-30"},
		{"2027-12-31", RepeatMonthly, "2028-01-31"}, // year rollover
		{"2027-01-31 09:30", RepeatMonthly, "2027-02-28 09:30"},
		{"2028-02-29", RepeatYearly, "2029-02-28"},
		{"2027-06-15", RepeatYearly, "2028-06-15"},
	}
	for _, c := range cases {
		task := Task{DueDate: c.due, Repeat: c.repeat}
		if got := task.nextDue(); got != c.want {
			t.Errorf("nextDue(%s, %s) = %q, want %q", c.due, c.repeat, got, c.want)
		}
	}
}

func TestClearingDueClearsRepeat(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add("standup", "2026-07-28", "", nil, RepeatWeekly); err != nil {
		t.Fatal(err)
	}
	if err := s.SetDue(1, ""); err != nil {
		t.Fatal(err)
	}
	if got := s.Tasks[0].Repeat; got != "" {
		t.Errorf("Repeat = %q, want empty after clearing due date", got)
	}
}

func TestLoadEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("  \n"), 0644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(path)
	if err := s.Load(); err != nil {
		t.Fatalf("Load of empty file: %v", err)
	}
	if len(s.Tasks) != 0 {
		t.Errorf("expected no tasks, got %d", len(s.Tasks))
	}
}

func TestSaveRoundTripLeavesNoTempFiles(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "a")
	mustAdd(t, s, "b")

	entries, err := os.ReadDir(filepath.Dir(s.Path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "tasks.json" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("dir contents = %v, want just tasks.json", names)
	}

	reloaded := NewStore(s.Path)
	if err := reloaded.Load(); err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Tasks) != 2 {
		t.Errorf("reloaded %d tasks, want 2", len(reloaded.Tasks))
	}
}

func TestNormalizeRepeat(t *testing.T) {
	cases := map[string]string{
		"daily": RepeatDaily, "d": RepeatDaily,
		"weekly": RepeatWeekly, "w": RepeatWeekly,
		"monthly": RepeatMonthly, "mo": RepeatMonthly,
		"yearly": RepeatYearly, "y": RepeatYearly,
	}
	for in, want := range cases {
		got, err := normalizeRepeat(in)
		if err != nil || got != want {
			t.Errorf("normalizeRepeat(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := normalizeRepeat("fortnightly"); err == nil {
		t.Error("expected error for invalid repeat")
	}
}

func mustAdd(t *testing.T, s *Store, text string) {
	t.Helper()
	if err := s.Add(text, "", "", nil, ""); err != nil {
		t.Fatalf("Add(%q): %v", text, err)
	}
}
