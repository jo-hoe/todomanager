# How to create OAuth credentials

* register an app in azure [https://portal.azure.com/#blade/Microsoft_AAD_IAM/ActiveDirectoryMenuBlade/RegisteredApps]
* create a Web App with "	Accounts in any organizational directory (Any Azure AD directory - Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)"
* add redirect url "http://localhost"
* create a secret
* use credentials with python scripts

## Mapping

* ClientID is "Application (client) ID"
* ClientSecret is value of created secret (not Secret ID)
