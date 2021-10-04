package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"

	"github.com/jo-hoe/gocommon/configuration"
	"github.com/jo-hoe/todomanager/service/emoji"
	"github.com/jo-hoe/todomanager/service/emoji/emojistrategy"
	"github.com/jo-hoe/todomanager/todoclient"
	"github.com/jo-hoe/todomanager/todoclient/microsoft"
	"golang.org/x/oauth2"
)

func main() {
	var listId string
	flag.StringVar(&listId, "listId", "", "Id of the list which will be modified")
	flag.Parse()

	provider := configuration.EnvironmentConfigProvider{}
	clientCredentials, err := provider.GetConfig("clientCredentials")
	logError(err)
	token, err := provider.GetConfig("token")
	logError(err)
	msClientConfig := microsoft.MSClientConfig{}
	err = json.Unmarshal([]byte(fmt.Sprintf("%v", token)), &msClientConfig.Token)
	logError(err)
	err = json.Unmarshal([]byte(fmt.Sprintf("%v", clientCredentials)), &msClientConfig.ClientCredentials)
	logError(err)
	httpClient := microsoft.NewClient(msClientConfig, saveToken)
	todo := microsoft.NewMSToDo(httpClient)
	emojify(todo, listId)
}

func logError(err error) {
	if err != nil {
		log.Fatalf("%v", err)
	}
}

func saveToken(token *oauth2.Token) {
	log.Printf("New Refresh token: %v", token.RefreshToken)
}

func emojify(todoclient todoclient.ToDoClient, parentItem string) {
	items, err := todoclient.GetChildrenTasks(parentItem)
	if err != nil {
		log.Fatalf("error during task update '%v'", err)
	}

	emojifier := emoji.NewDefaultEmojifier(&emojistrategy.BeforeText{})

	for _, item := range items {
		if !emojifier.HasEmoji(item.Title) {
			emojifiedTitle, insertedEmojis := emojifier.Emojify(item.Title)
			item.Title = emojifiedTitle
			if insertedEmojis > 0 {
				err := todoclient.UpdateTask(item)
				if err != nil {
					log.Fatalf("error during task update '%v'", err)
				}
			}
		}
	}
}
