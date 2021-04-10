package client

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

const listURL = "https://graph.microsoft.com/v1.0/me/todo/lists/"

type MSToDo struct {
	client    *http.Client
	taskCache map[string]msTask
}

type msList struct {
	ID string `json:"id"`
}

type msTask struct {
	ID          string      `json:"id"`
	DisplayName string      `json:"displayName"`
	DueDate     dueDateTime `json:"dueDateTime"`
	ListID      string
}

type dueDateTime struct {
	DateTime time.Time `json:"id" examples:"2020-08-25T04:00:00.0000000"`
}

func NewMSToDo(client *http.Client) *MSToDo {
	mstodo := &MSToDo{
		client:    client,
		taskCache: make(map[string]msTask),
	}
	return mstodo
}

// GetAllTask returns all tasks.
// Items will be kepted in a volatile RAM
func (msToDo *MSToDo) GetAllTask() (tasks []ToDoTask) {
	taskLists := msToDo.getTaskLists()

	result := make([]ToDoTask, 0)
	msToDo.taskCache = make(map[string]msTask)

	for _, taskList := range taskLists {
		tasksInList := msToDo.getTasksForList(taskList.ID)

		for _, task := range tasksInList {
			task.ListID = taskList.ID

			result = append(result, ToDoTask{
				ID:      task.ID,
				Title:   task.DisplayName,
				DueDate: task.DueDate.DateTime,
			})

			msToDo.taskCache[task.ID] = task
		}
	}

	return result
}

func (msToDo *MSToDo) UpdateTask(task ToDoTask) error {
	if len(msToDo.taskCache) == 0 {
		msToDo.GetAllTask()
	}

	listId := msToDo.taskCache[task.ID].ListID

	payload, _ := json.Marshal(msToDo)
	req, _ := http.NewRequest(http.MethodPut, listURL+listId, bytes.NewBuffer(payload))
	_, err := msToDo.client.Do(req)

	return err
}

func (msToDo *MSToDo) getTasksForList(listID string) []msTask {
	tasks := []msTask{}
	msToDo.getDecoder(listURL+listID, &tasks)
	return tasks
}

func (msToDo *MSToDo) getTaskLists() []msList {
	lists := []msList{}
	msToDo.getDecoder(listURL, &lists)
	return lists
}

func (msToDo *MSToDo) getDecoder(url string, data interface{}) {
	resp, err := msToDo.client.Get(url)
	perror(err)
	defer resp.Body.Close()
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&data)
}

func perror(err error) {
	if err != nil {
		panic(err)
	}
}
