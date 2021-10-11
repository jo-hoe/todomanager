# Emojifier Lambda Function

Function uses AWS Parameter Store to keep secets and configs. The paths to those parameteres is a combination of the ARN of the Lambda function, the service name, and the keys

## Example for parameter paths

```example paths
/arn/aws/lambda/eu-central-1/716925305540/function/emoijfier/mstodo/clientCredentials
/arn/aws/lambda/eu-central-1/716925305540/function/emoijfier/mstodo/parents
/arn/aws/lambda/eu-central-1/716925305540/function/emoijfier/mstodo/token
/arn/aws/lambda/eu-central-1/716925305540/function/emoijfier/todoist/parents
/arn/aws/lambda/eu-central-1/716925305540/function/emoijfier/todoist/token
```

## Build

### Prerequisites

Go library has to be zipped in a specific way using an AWS tool. You may download it using this command

```powershell
go.exe get -u github.com/aws/aws-lambda-go/cmd/build-lambda-zip
```

Build Lambda function in PowerShell

```powershell
$env:GOOS = "linux"
$env:CGO_ENABLED = "0"
$env:GOARCH = "amd64"
go build -o main main.go
~\Go\Bin\build-lambda-zip.exe -output main.zip main
```

## Links

[Docu on how to build and deploy](https://docs.aws.amazon.com/lambda/latest/dg/golang-package.html)
