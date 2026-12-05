---
name: create-golang-service
description: Use when the the user wants to create a new Golang micro-service or when the context of the conversation implies the creation of a new Golang micro-service
---
# Overview

# Workflow

## Step 1: Go to the services folder

Check your current location. If your current path does not include `/ecommercehub/services` you need to navigate to this location.

**IMPORTANT:** DO NOT run any commands if you are not explicitly in the `/ecommercehub/services` folder.

## Step 2: Create the Golang project

If no name is provided, ask the user for the name of the service.

## Step 2.1: Create main.go

Create the `main.go` file in the project root and write:

```Go
func main() {
  // Your code here
}
```

## Step 2.2: Initialize Go module

Run:

```Shell
go mod init <module-name>
```

## Step 3: Finalize

Write a README.md file within the project with the following content:

```Markdown
**Generate protocole buffer files**

```Shell
# install: https://buf.build/docs/installation

buf lint

buf generate

cd gen

go mod init <project-name>/gen

go mod tidy   # pulls google.golang.org/grpc and protobuf

cd ..

go work init ./gen ./services/<project-to-link-1> ./services/<project-to-link-2>
```

Create a folder called `internal` in the project and also a `tests` folder.
