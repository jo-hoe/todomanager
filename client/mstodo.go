package client

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"net/url"

	"golang.org/x/oauth2"
)

var (
	conf *oauth2.Config
	ctx  context.Context
)

type MSToDo struct {
	client *http.Client
}

func NewMSToDo(applicationId string, clientSecret string, tenantId string) *MSToDo {
	mstodo:= &MSToDo{
		client: nil,
	}
	mstodo.initializOAuth(applicationId, clientSecret, tenantId)
	return mstodo
}

func (msToDo *MSToDo) GetAllTask() (tasks []ToDoTask) {
	return nil
}

func (msToDo *MSToDo) UpdateTask(task ToDoTask) error {
	return nil
}

func (msToDo *MSToDo) callbackHandler(w http.ResponseWriter, r *http.Request) {
	queryParts, _ := url.ParseQuery(r.URL.RawQuery)

	// Use the authorization code that is pushed to the redirect
	// URL.
	code := queryParts["code"][0]
	log.Printf("code: %s\n", code)

	// Exchange will do the handshake to retrieve the initial access token.
	tok, err := conf.Exchange(ctx, code)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Token: %s", tok)
	// The HTTP Client returned by conf.Client will refresh the token as necessary.
	msToDo.client = conf.Client(ctx, tok)
}

func (msToDo *MSToDo) initializOAuth(applicationId string, clientSecret string, tenantId string) {
	ctx = context.Background()
	conf = &oauth2.Config{
		ClientID:     applicationId,
		ClientSecret: clientSecret,
		Scopes:       []string{"offline_access", "Tasks.ReadWrite"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://login.microsoftonline.com/" + applicationId + "/oauth2/v2.0/authorize",
			TokenURL: "https://login.microsoftonline.com/" + applicationId + "/oauth2/v2.0/token",
		},
		// my own callback URL
		RedirectURL: "http://127.0.0.1:9999/oauth/callback",
	}

	// add transport for self-signed certificate to context
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	sslcli := &http.Client{Transport: tr}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, sslcli)

	http.HandleFunc("/oauth/callback", msToDo.callbackHandler)
	log.Fatal(http.ListenAndServe(":9999", nil))
}
