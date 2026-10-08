package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Store struct {
	Path  string
	Tasks []Task
}

func NewStore(path string) *Store {
	return &Store{Path: path}
}

func (s *Store) Load() error {
	data, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		s.Tasks = []Task{}
		return nil
	}
	if err != nil {
		return err
	}
	// Treat an empty file the same as a missing one.
	if len(bytes.TrimSpace(data)) == 0 {
		s.Tasks = []Task{}
		return nil
	}
	return json.Unmarshal(data, &s.Tasks)
}

func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.Tasks, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	// Write to a temp file and rename it into place so a crash mid-write
	// can't leave a truncated tasks file behind.
	tmp, err := os.CreateTemp(dir, ".tasks-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.Path)
}

func (s *Store) Add(text, dueDate, priority string, tags []string, repeat string) error {
	nextID := s.nextID()
	s.Tasks = append(s.Tasks, Task{
		ID:       nextID,
		Text:     text,
		Done:     false,
		DueDate:  dueDate,
		Priority: priority,
		Tags:     tags,
		Repeat:   repeat,
	})
	return s.Save()
}

// nextID returns one more than the highest existing task ID so IDs stay
// unique even after tasks are deleted.
func (s *Store) nextID() int {
	max := 0
	for _, t := range s.Tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func (s *Store) Find(id int) (int, error) {
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			return i, nil
		}
	}
	return -1, errors.New("task not found")
}

// SetDue updates the due date of an existing task. An empty dueDate clears
// it, along with any repeat interval, since a repeat needs a due date to
// advance from.
func (s *Store) SetDue(id int, dueDate string) error {
	i, err := s.Find(id)
	if err != nil {
		return err
	}
	s.Tasks[i].DueDate = dueDate
	if dueDate == "" {
		s.Tasks[i].Repeat = ""
	}
	return s.Save()
}

// SetPriority updates a task's priority. An empty value clears it.
func (s *Store) SetPriority(id int, priority string) error {
	i, err := s.Find(id)
	if err != nil {
		return err
	}
	s.Tasks[i].Priority = priority
	return s.Save()
}

// Edit replaces a task's text.
func (s *Store) Edit(id int, text string) error {
	i, err := s.Find(id)
	if err != nil {
		return err
	}
	s.Tasks[i].Text = text
	return s.Save()
}

// UpdateTags adds and removes tags on a task. Adds win over removes when a
// tag appears in both, and duplicates are avoided.
func (s *Store) UpdateTags(id int, add, remove []string) error {
	i, err := s.Find(id)
	if err != nil {
		return err
	}
	t := &s.Tasks[i]
	for _, r := range remove {
		for j := 0; j < len(t.Tags); j++ {
			if strings.EqualFold(t.Tags[j], r) {
				t.Tags = append(t.Tags[:j], t.Tags[j+1:]...)
				j--
			}
		}
	}
	for _, a := range add {
		if !t.hasTag(a) {
			t.Tags = append(t.Tags, a)
		}
	}
	return s.Save()
}

// SetRepeat updates a task's repeat interval. An empty value clears it.
func (s *Store) SetRepeat(id int, repeat string) error {
	i, err := s.Find(id)
	if err != nil {
		return err
	}
	s.Tasks[i].Repeat = repeat
	return s.Save()
}

// Complete marks a task as done. For a recurring task with a due date it
// instead rolls the due date forward to the next occurrence and leaves the
// task pending; the returned bool reports whether that rescheduling happened.
func (s *Store) Complete(id int) (rescheduled bool, err error) {
	i, err := s.Find(id)
	if err != nil {
		return false, err
	}
	t := &s.Tasks[i]
	if t.Repeat != "" {
		if _, ok := t.Due(); ok {
			t.DueDate = t.nextDue()
			return true, s.Save()
		}
	}
	t.Done = true
	return false, s.Save()
}

// Reopen marks a completed task as not done.
func (s *Store) Reopen(id int) error {
	i, err := s.Find(id)
	if err != nil {
		return err
	}
	s.Tasks[i].Done = false
	return s.Save()
}

// ClearDone removes every completed task and returns how many were removed.
func (s *Store) ClearDone() (int, error) {
	kept := s.Tasks[:0]
	removed := 0
	for _, t := range s.Tasks {
		if t.Done {
			removed++
			continue
		}
		kept = append(kept, t)
	}
	s.Tasks = kept
	if removed == 0 {
		return 0, nil
	}
	s.renumber()
	return removed, s.Save()
}

func (s *Store) Delete(id int) error {
	i, err := s.Find(id)
	if err != nil {
		return err
	}
	s.Tasks = append(s.Tasks[:i], s.Tasks[i+1:]...)
	s.renumber()
	return s.Save()
}

// renumber reassigns sequential IDs (1..N, in current slice order) after
// tasks are removed, so IDs stay contiguous instead of leaving gaps.
func (s *Store) renumber() {
	for i := range s.Tasks {
		s.Tasks[i].ID = i + 1
	}
}
