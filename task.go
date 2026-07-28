package main
import "time"


type Task struct {
    ID   int    `json:"id"`
    Text string `json:"text"`
    Done bool   `json:"done"`
	DueDate *time.Time `json:"due_date,omitempty"`
}
