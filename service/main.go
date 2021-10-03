package main

import (
	"encoding/json"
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
	emojify(todo, "AQMkADAwATY3ZmYAZS1jNzk1LWE1MDYtMDACLTAwCgAuAAADDk4oD9Cnukac1z0nu-lhqAEAsBrR7ADzpkyKMc-OkP7jggAEgz_m7gAAAA==")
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
	items := todoclient.GetChildrenTasks(parentItem)

	emojifier := emoji.NewDefaultEmojifier(&emojistrategy.BeforeText{})

	for _, item := range items {
		if !emojifier.HasEmoji(item.Title) {
			log.Printf("Before '%s' After '%s'", item.Title, emojifier.Emojify(item.Title))
		}
	}
}
