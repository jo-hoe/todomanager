package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/jo-hoe/serverless-toolbox/configuration"
	"github.com/jo-hoe/serverless-toolbox/repository/aws"
	"github.com/jo-hoe/todomanager/service/emoji"
	"github.com/jo-hoe/todomanager/service/emoji/emojistrategy"
	"github.com/jo-hoe/todomanager/todoclient"
	"github.com/jo-hoe/todomanager/todoclient/microsoft"
	"github.com/jo-hoe/todomanager/todoclient/todoist"
	"golang.org/x/oauth2"
)

const awsRegionVariableName = "AWS_REGION"
const taskParents = "parents"
const tokenVariableName = "token"

const msConfigPath = "mstodo/"
const msclientCredentialsVariableName = "clientCredentials"

const todoistConfigPath = "todoist/"

var region string
var baseParameterPath string

func main() {
	lambda.Start(routine)
}

func routine(ctx context.Context) error {
	err := initialize(ctx)
	if err != nil {
		return err
	}

	errorQueue := make(chan error)

	go doMSToDo(errorQueue)
	go doTodoist(errorQueue)

	for i := 0; i < 2; i++ {
		err = <-errorQueue
		if err != nil {
			log.Printf("error during emojification '%v'", err)
		}
	}

	return err
}

func doTodoist(errorQueue chan error) {
	todoistParents, err := getProjectList(todoistConfigPath)
	if err != nil {
		log.Printf("could not find todoist parents '%v'", err)
		errorQueue <- err
	}
	repo := aws.NewStringSSMParameterStoreRepo(baseParameterPath+todoistConfigPath, aws.NewSSMSession(region))
	provider := configuration.NewRepositoryConfigProvider(repo)
	token, err := provider.GetConfig(tokenVariableName)
	if err != nil {
		log.Printf("could not find todoist token '%v'", err)
		errorQueue <- err
	}
	todoistClient := todoist.NewTodoistClient(todoist.NewTodoistHttpClient(token.(string)))
	errorQueue <- emojify(todoistClient, todoistParents)
}

func doMSToDo(errorQueue chan error) {
	msToDo, err := getMSToDo()
	if err != nil {
		log.Printf("error ms client creation '%v'", err)
		errorQueue <- err
	}
	msProjectList, err := getProjectList(msConfigPath)
	if err != nil {
		log.Printf("error retrieving ms project list '%v'", err)
		errorQueue <- err
	}

	errorQueue <- emojify(msToDo, msProjectList)
}

func emojify(todoclient todoclient.ToDoClient, parentItems []string) error {
	for _, parentItem := range parentItems {
		// could be done concurrent
		items, err := todoclient.GetChildrenTasks(parentItem)
		if err != nil {
			log.Printf("error during task update '%v'", err)
		}

		emojifier := emoji.NewDefaultEmojifier(&emojistrategy.BeforeText{})

		for _, item := range items {
			if !emojifier.HasEmoji(item.Title) {
				emojifiedTitle, insertedEmojis := emojifier.Emojify(item.Title)
				item.Title = emojifiedTitle
				if insertedEmojis > 0 {
					err := todoclient.UpdateTask(item)
					if err != nil {
						log.Printf("error during task update '%v'", err)
					} else {
						return err
					}
				}
			}
		}
	}

	return nil
}

func getProjectList(path string) ([]string, error) {
	repo := aws.NewStringSSMParameterStoreRepo(baseParameterPath+path, aws.NewSSMSession(region))
	provider := configuration.NewRepositoryConfigProvider(repo)
	items, err := provider.GetConfig(taskParents)
	if err != nil {
		return nil, err
	}
	return strings.Split(items.(string), ";"), err
}

func initialize(ctx context.Context) error {
	// setup base path of parameter store to arn name
	lambdaContext, _ := lambdacontext.FromContext(ctx)
	arn := lambdaContext.InvokedFunctionArn
	// replaces ':' in arn with '/'
	baseParameterPath = "/" + strings.Replace(arn, ":", "/", -1) + "/"

	// get aws region of the lambda function
	// (could have also been derived from arn via regex)
	provider := configuration.EnvironmentConfigProvider{}
	regionInterface, err := provider.GetConfig(awsRegionVariableName)
	region = regionInterface.(string)

	return err
}

func getMSToDo() (*microsoft.MSToDo, error) {
	repo := aws.NewStringSSMParameterStoreRepo(baseParameterPath+msConfigPath, aws.NewSSMSession(region))
	provider := configuration.NewRepositoryConfigProvider(repo)
	tokenSaver := MSTokenSaver{
		configRepo: provider,
	}

	config, err := getMSClientConfig(provider)
	if err != nil {
		return nil, err
	}
	httpClient := microsoft.NewClient(*config, tokenSaver.saveMsToken)
	return microsoft.NewMSToDo(httpClient), nil
}

func getMSClientConfig(configProvider *configuration.RepositoryConfigProvider) (*microsoft.MSClientConfig, error) {
	msClientConfig := microsoft.MSClientConfig{}

	// get client credentials
	clientCredentials, err := configProvider.GetConfig(msclientCredentialsVariableName)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal([]byte(fmt.Sprintf("%v", clientCredentials)), &msClientConfig.ClientCredentials)
	if err != nil {
		return nil, fmt.Errorf("error during ms client credential parsing %v", err)
	}

	// get token
	token, err := configProvider.GetConfig(tokenVariableName)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal([]byte(fmt.Sprintf("%v", token)), &msClientConfig.Token)
	if err != nil {
		return nil, fmt.Errorf("error during ms token parsing %v", err)
	}

	return &msClientConfig, err
}

type MSTokenSaver struct {
	configRepo *configuration.RepositoryConfigProvider
}

func (tokenSaver MSTokenSaver) saveMsToken(token *oauth2.Token) {
	err := tokenSaver.configRepo.SetConfig(tokenVariableName, token)
	if err != nil {
		log.Printf("could not save token '%v'", err)
	}
}
