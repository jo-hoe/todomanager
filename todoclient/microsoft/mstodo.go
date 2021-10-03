package microsoft

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jo-hoe/todomanager/todoclient"
)

const listURL = "https://graph.microsoft.com/v1.0/me/todo/lists/"

type MSToDo struct {
	client    *http.Client
	taskCache map[string]msTask
}

type msTask struct {
	ID           string    `json:"id"`
	DisplayName  string    `json:"displayName"`
	DueDate      time.Time `json:"dueDateTime"`
	CreationDate time.Time `json:"createdDateTime"`
	ListID       string
}

type msLists struct {
	OdataContext  string        `json:"@odata.context"`
	OdataNextlink string        `json:"@odata.nextLink,omitempty"`
	Value         []listDetails `json:"value"`
}

type listDetails struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

type msTasks struct {
	OdataNextlink string `json:"@odata.nextLink,omitempty"`
	Value         []struct {
		DueDateTime struct {
			DateTime string `json:"dateTime" examples:"2020-08-25T04:00:00.0000000"`
		} `json:"dueDateTime"`
		ID               string    `json:"id"`
		Title            string    `json:"title"`
		CreationDateTime time.Time `json:"createdDateTime"`
	} `json:"value"`
}

func NewMSToDo(client *http.Client) *MSToDo { // add config store here
	mstodo := &MSToDo{
		client:    client,
		taskCache: make(map[string]msTask),
	}
	return mstodo
}

// GetAllTask returns all tasks.
// Items will be kepted in a volatile RAM
func (msToDo *MSToDo) GetAllTasks() (tasks []todoclient.ToDoTask) {
	taskLists := msToDo.getTaskLists()

	result := make([]todoclient.ToDoTask, 0)
	msToDo.taskCache = make(map[string]msTask)

	for _, taskList := range taskLists.Value {
		tasksInList := msToDo.getChildrenMSTasks(taskList.ID)
		msTasks := msToDo.processChildren(taskList.ID, tasksInList)
		result = append(result, msTasks...)
	}

	return result
}

// Converts items to OData items to generic ToDoTasks and updates the internal cache
func (msToDo *MSToDo) processChildren(listId string, tasksInList []msTask) (tasks []todoclient.ToDoTask) {
	result := make([]todoclient.ToDoTask, 0)

	for _, task := range tasksInList {
		task.ListID = listId

		result = append(result, todoclient.ToDoTask{
			ID:           task.ID,
			Title:        task.DisplayName,
			DueDate:      task.DueDate,
			CreationTime: task.CreationDate,
		})

		msToDo.taskCache[task.ID] = task
	}

	return result
}

func (msToDo *MSToDo) UpdateTask(task todoclient.ToDoTask) error {
	if len(msToDo.taskCache) == 0 {
		msToDo.GetAllTasks()
	}

	msTask := msToDo.taskCache[task.ID]
	listId := msTask.ListID

	payload, _ := json.Marshal(msTask)
	req, _ := http.NewRequest(http.MethodPut, listURL+listId+"/tasks/"+task.ID, bytes.NewBuffer(payload))
	_, err := msToDo.client.Do(req)

	return err
}

func (msToDo *MSToDo) GetChildrenTasks(parentId string) (tasks []todoclient.ToDoTask) {
	return msToDo.processChildren(parentId, msToDo.getChildrenMSTasks(parentId))
}

func (msToDo *MSToDo) getChildrenMSTasks(parentId string) []msTask {
	result := []msTask{}
	timeDueDateLayout := "2006-01-02T15:04:05.9999999" // this weird MS format is not used consistently in JSON object
	url := listURL + parentId + "/tasks"
	for url != "" {
		tasks := msTasks{}
		msToDo.getData(url, &tasks)

		for _, task := range tasks.Value {
			deserializedTime, err := time.Parse(timeDueDateLayout, task.DueDateTime.DateTime)
			if err != nil {
				deserializedTime = time.Time{}
			}
			result = append(result, msTask{
				ID:           task.ID,
				DisplayName:  task.Title,
				DueDate:      deserializedTime,
				CreationDate: task.CreationDateTime,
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
	if err != nil {
		log.Printf("Error after GET call:%s", err.Error())
	}
	defer resp.Body.Close()
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&data)
	if err != nil {
		log.Printf("Could not decode data :%v", err)
	}
}
