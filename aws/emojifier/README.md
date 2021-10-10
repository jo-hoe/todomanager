# AWS Lambda function

## Prerequisites

Go library has to be zipped in a specific way using an AWS tool. You may download it using this command

```powershell
go.exe get -u github.com/aws/aws-lambda-go/cmd/build-lambda-zip
```

## Build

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
