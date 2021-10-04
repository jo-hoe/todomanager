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
	GetAllTasks() (tasks []ToDoTask, err error)
	GetChildrenTasks(parentId string) (tasks []ToDoTask, err error)
	UpdateTask(task ToDoTask) error
}
