package microsoft

import (
	"bytes"
	"io/ioutil"
	"net/http"
	"testing"
)

// RoundTripFunc .
type RoundTripFunc func(req *http.Request) *http.Response

// RoundTrip .
func (f RoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req), nil
}

//NewTestClient returns *http.Client with Transport replaced to avoid making real calls
func NewTestClient(fn RoundTripFunc) *http.Client {
	return &http.Client{
		Transport: RoundTripFunc(fn),
	}
}

func TestMSToDo_GetAllTask(t *testing.T) {
	client := 

	api := NewMSToDo(client)

	api.GetAllTask()
}

func createTestClient(){
	NewTestClient(func(req *http.Request) *http.Response {
		// Test request parameters
		if req.URL.String().HasSuffix("lists/") 
		return &http.Response{
			StatusCode: 200,
			// Send response to be tested
			Body: ioutil.NopCloser(bytes.NewBufferString()),
			// Must be set to non-nil value or it panics
			Header: make(http.Header),
		}
	})
}

const demoList = `{
	"@odata.context": "https://graph.microsoft.com/v1.0/$metadata#users('something.something%40outlook.com')/todo/lists",
	"value": [
		{
			"@odata.etag": "abc",
			"displayName": "Alist",
			"id": "xyz",
			"isOwner": true,
			"isShared": false,
			"wellknownListName": "none"
		},
		{
			"@odata.etag": "def",
			"displayName": "Blist",
			"id": "zyx",
			"isOwner": true,
			"isShared": false,
			"wellknownListName": "none"
		}
	]
}`

const demoTasks = `{
    "@odata.context": "https://graph.microsoft.com/v1.0/$metadata#users('someone.someone%40outlook.com')/todo/lists('demo')/tasks",
    "@odata.nextLink": "https://graph.microsoft.com/v1.0/me/todo/lists/demo/tasks?$top=100skip=100",
    "value": [{
            "@odata.etag": "demo",
            "body": {
                "content": "",
                "contentType": "text"
            },
            "completedDateTime": {
                "dateTime": "2021-04-04T00:00:00.0000000",
                "timeZone": "UTC"
            },
            "createdDateTime": "2021-04-04T10:27:46.6543589Z",
            "id": "atask",
            "importance": "high",
            "isReminderOn": false,
            "lastModifiedDateTime": "2021-04-04T11:53:53.2660551Z",
            "status": "completed",
            "title": "Banana"
        }, {
            "@odata.etag": "demo2",
            "body": {
                "content": "",
                "contentType": "text"
            },
            "completedDateTime": {
                "dateTime": "2021-04-04T00:00:00.0000000",
                "timeZone": "UTC"
            },
            "createdDateTime": "2021-04-04T10:27:41.5936152Z",
            "id": "btask",
            "importance": "high",
            "isReminderOn": false,
            "lastModifiedDateTime": "2021-04-04T11:53:52.9365041Z",
            "status": "completed",
            "title": "Raspberry"
        }
    ]
}`

const demoTasks2 = `{
    "@odata.context": "https://graph.microsoft.com/v1.0/$metadata#users('someone.someone%40outlook.com')/todo/lists('demo')/tasks",
    "value": [{
            "@odata.etag": "demo",
            "body": {
                "content": "",
                "contentType": "text"
            },
            "completedDateTime": {
                "dateTime": "2021-04-04T00:00:00.0000000",
                "timeZone": "UTC"
            },
            "dueDateTime": {
                "dateTime": "2021-04-04T22:00:00.0000000",
                "timeZone": "UTC"
            },
            "createdDateTime": "2021-04-04T10:27:46.6543589Z",
            "id": "btask",
            "importance": "high",
            "isReminderOn": false,
            "lastModifiedDateTime": "2021-04-04T11:53:53.2660551Z",
            "status": "completed",
            "title": "Tomato"
        }
    ]
}`