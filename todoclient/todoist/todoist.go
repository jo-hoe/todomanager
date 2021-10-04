package todoist

import (
	"net/http"
	"time"

	"github.com/jo-hoe/todomanager/todoclient"
)

type TodoistClient struct {
	httpClient *http.Client
}

type TodoistTask struct {
	ID        int64      `json:"id"`
	ProjectID int64      `json:"project_id"`
	Content   string     `json:"content"`
	Created   time.Time  `json:"created" examples:"2020-04-06T07:31:55Z"`
	Due       TodoistDue `json:"due,omitempty"`
	URL       string     `json:"url"`
}

type TodoistDue struct {
	Date string `json:"date,omitempty" examples:"2021-11-08"`
}

func NewTodoistClient(httpClient *http.Client) *TodoistClient {
	client := &TodoistClient{
		httpClient: httpClient,
	}
	return client
}

func (client *TodoistClient) GetAllTasks() (tasks []todoclient.ToDoTask, err error) {
	//client.httpClient.Get("https://api.todoist.com/rest/v1/tasks")

	return nil, nil
}

func (client *TodoistClient) GetChildrenTasks(parentId string) (tasks []todoclient.ToDoTask, err error) {
	return nil, nil
}

func (client *TodoistClient) UpdateTask(task todoclient.ToDoTask) error {
	return nil
}
