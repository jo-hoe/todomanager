# rundown

* register an app in azure [https://portal.azure.com/#blade/Microsoft_AAD_IAM/ActiveDirectoryMenuBlade/RegisteredApps]
* create a Web App with "Personal Microsoft accounts only"
* add redirect url "http://localhost"
* add a secret

## how to build a http client for ms to do

```golang
func buildClient(applicationId string, clientSecret string, tenantId string, callbackUrl string, token *oauth2.Token) *http.Client {
 ctx := context.Background()

 conf := oauth2.Config{
  ClientID:     applicationId,
  ClientSecret: clientSecret,
  Scopes:       []string{"offline_access", "Tasks.ReadWrite"},
  Endpoint: oauth2.Endpoint{
   AuthURL:  "https://login.microsoftonline.com/" + tenantId + "/oauth2/v2.0/authorize",
   TokenURL: "https://login.microsoftonline.com/" + tenantId + "/oauth2/v2.0/token",
  },
  // my own callback URL
  RedirectURL: callbackUrl,
 }

 return conf.Client(ctx, token)
}
```
