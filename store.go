package main

import (
    "encoding/json"
	"errors"
    "os"
	"time"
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
    return os.WriteFile(s.Path, data, 0644)
}


func (s *Store) Add(text string, due *time.Time) error{
	nextID := len(s.Tasks) + 1
	s.Tasks = append(s.Tasks, Task{ID: nextID, Text: text, Done: false, DueDate: due})
	return s.Save()
}

func (s *Store) Find(id int) (int, error) {
    for i := range s.Tasks {
        if s.Tasks[i].ID == id {
            return i, nil
        }
    }
    return -1, errors.New("task not found")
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