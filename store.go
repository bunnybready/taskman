package main

import (
    "encoding/json"
	"errors"
    "os"
    "path/filepath"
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
    return json.Unmarshal(data, &s.Tasks)
}

func (s *Store) Save() error {
    data, err := json.MarshalIndent(s.Tasks, "", "  ")
    if err != nil {
        return err
    }
    if err := os.MkdirAll(filepath.Dir(s.Path), 0755); err != nil {
        return err
    }
    return os.WriteFile(s.Path, data, 0644)
}


func (s *Store) Add(text string, dueDate string) error {
	nextID := s.nextID()
	s.Tasks = append(s.Tasks, Task{ID: nextID, Text: text, Done: false, DueDate: dueDate})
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

// SetDue updates the due date of an existing task. An empty dueDate clears it.
func (s *Store) SetDue(id int, dueDate string) error {
    i, err := s.Find(id)
    if err != nil {
        return err
    }
    s.Tasks[i].DueDate = dueDate
    return s.Save()
}

func (s *Store) Complete(id int) error {
    i, err := s.Find(id)
    if err != nil {
        return err
    }
    s.Tasks[i].Done = true
    return s.Save()
}

func (s *Store) Delete(id int) error {
    i, err := s.Find(id)
    if err != nil {
        return err
    }
    s.Tasks = append(s.Tasks[:i], s.Tasks[i+1:]...)
    return s.Save()
}