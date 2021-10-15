# Token Test

## Authorization Code Flow

Creates a http server and generates a token for a given scope.

## API List

Test the token to by quering the todo lists

## Visual Studio Code Example Config

```json
...
       {
            "name": "Authorization Code Flow",
            "type": "python",
            "request": "launch",
            "program": "${workspaceFolder}/poc/authorization_code_flow.py",
            "console": "integratedTerminal",
            "args": [
                "--client_id",
                "7c9...",
                "--client_secret",
                "CVz...",,
                "--scope",
                "offline_access Tasks.ReadWrite"
                "--tenant_id",
                "common"
            ]
        },
        {
            "name": "API List",
            "type": "python",
            "request": "launch",
            "program": "${workspaceFolder}/poc/api_test_lists.py",
            "console": "integratedTerminal",
            "args": [
                "--token",
                "EwB..."
            ]
        },
...
```
