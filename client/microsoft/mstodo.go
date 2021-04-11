package microsoft

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	client ".."
)

const listURL = "https://graph.microsoft.com/v1.0/me/todo/lists/"

type MSToDo struct {
	client    *http.Client
	taskCache map[string]msTask
}

type msTask struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"displayName"`
	DueDate     time.Time `json:"dueDateTime"`
	ListID      string
}

type msLists struct {
	OdataContext  string `json:"@odata.context"`
	OdataNextlink string `json:"@odata.nextLink,omitempty"`
	Value         []struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
	} `json:"value"`
}

type msTasks struct {
	OdataNextlink string `json:"@odata.nextLink,omitempty"`
	Value         []struct {
		DueDateTime struct {
			DateTime time.Time `json:"id" examples:"2020-08-25T04:00:00.0000000"`
		}
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"value"`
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
func (msToDo *MSToDo) GetAllTask() (tasks []client.ToDoTask) {
	taskLists := msToDo.getTaskLists()

	result := make([]client.ToDoTask, 0)
	msToDo.taskCache = make(map[string]msTask)

	for _, taskList := range taskLists.Value {
		tasksInList := msToDo.getTasksForList(taskList.ID)

		for _, task := range tasksInList {
			task.ListID = taskList.ID

			result = append(result, client.ToDoTask{
				ID:      task.ID,
				Title:   task.DisplayName,
				DueDate: task.DueDate,
			})

			msToDo.taskCache[task.ID] = task
		}
	}

	return result
}

func (msToDo *MSToDo) UpdateTask(task client.ToDoTask) error {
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
	result := []msTask{}

	url := listURL + listID + "/tasks"
	for url != "" {
		tasks := msTasks{}
		msToDo.getData(url, &tasks)
		for _, task := range tasks.Value {
			result = append(result, msTask{
				ID:          task.ID,
				DisplayName: task.Title,
				DueDate:     task.DueDateTime.DateTime,
			})
		}
		url = tasks.OdataNextlink
	}
	return result
}

func (msToDo *MSToDo) getTaskLists() msLists {
	lists := msLists{}
	url := listURL
	for url != "" {
		tmpList := msLists{}
		msToDo.getData(listURL, &tmpList)
		lists.Value = append(lists.Value, tmpList.Value...)
		url = lists.OdataNextlink
	}
	return lists
}

func (msToDo *MSToDo) getData(url string, data interface{}) {
	resp, err := msToDo.client.Get(url)
	perror(err)
	defer resp.Body.Close()
	decoder := json.NewDecoder(resp.Body)
	decoder.Decode(&data)
}

func perror(err error) {
	if err != nil {
		panic(err)
	}
}
