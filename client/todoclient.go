package client

type ToDoTask struct {
	Title string
	
}

// ToDoClient
type ToDoClient interface {
	GetAllTask() (tasks []ToDoTask)
	UpdateTask(task ToDoTask) error
}
