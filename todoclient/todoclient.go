package todoclient

import (
	"time"
)

type ToDoTask struct {
	ID           string
	Title        string
	DueDate      time.Time
	CreationTime time.Time
}

type ToDoClient interface {
	GetAllTask() (tasks []ToDoTask)
	UpdateTask(task ToDoTask) error
}
