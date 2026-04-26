# AWS

## Functions

For AWS functions we utilise event based AWS Lambda functions. Read more about AWS Lambda and it's pricing [here](https://aws.amazon.com/pm/lambda). 

Currently for AWS functions we support Python, NodeJS and Golang.

### Python

#### File Structure
```
.
├── src
│   └── task1
│       ├── handler.py
│       ├── lib
│       │   ├── __init__.py
│       │   └── lib.py
│       └── requirements.txt
└── workflow.json
```
If the function makes use of external dependencies, a requirements.txt must be located inside the same directory as the handler. Any subsequent imports must be children of the handler directory.

#### Handler
```python
# handler.py

import lib

def handler(event, context):
    input = event["num"]
    ouptut = lib.process(input)

    return {
        "output": output
    }
```
If there is an output, it must be an object that can be serialised to JSON. For more information on writing lambdas in python, view the [aws docs](https://docs.aws.amazon.com/lambda/latest/dg/python-handler.html).

#### Defintion
```json
{
    "id": "task1",
    "type": "function",
    "config": {
        "cloud": "aws",
        "runtime": "python3.14",
        "memory": 128,
        "timeout": 10,
        "handler": "./src/task1/handler.handler"
    },
    "inputs": [{
        "task_id": "task0",
        "output_id": "num"
    }],
    "outputs": [{
        "id": "output",
        "type": "number"
    }]
}
```

### Node

#### File Structure
```
.
├── src
│   └── task1
│       ├── handler.js
│       ├── lib
│       │   └── lib.js
│       └── package.json
└── workflow.json
```
If the function makes use of external dependencies, a package.json file must be located inside the same directory as the handler. Any subsequent imports must be children of the handler directory.

#### Handler
```javascript
// handler.js

import { process } from "./lib/lib.js"

export const handler = (event) => {
    const input = event.num
    const output = process(num)

    return {
        "output": output
    } 
}
```
We make use of the event based lambda functions, for more information on writing lambdas, view the [aws docs](https://docs.aws.amazon.com/lambda/latest/dg/nodejs-handler.html). If there is an output, it must be an object that can be serialised to JSON.

#### Definition
```json
{
    "id": "task1",
    "type": "function",
    "config": {
        "cloud": "aws",
        "runtime": "nodejs24.x",
        "memory": 128,
        "timeout": 10,
        "handler": "./src/task1/handler.handler"
    },
    "inputs": [{
        "task_id": "task0",
        "output_id": "num"
    }],
    "outputs": [{
        "id": "output",
        "type": "number"
    }]
}
```

### Go

#### File Structure
```
.
├── go.mod
├── src
│   ├── lib
│   │   └── lib.go
│   └── task1
│       └── main.go
└── workflow.json
```
As go is compiled before uploading to AWS, imports can be anywhere in the file tree.

#### Handler
```go
// main.go

package main

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-lambda-go/lambda"
    "your-module/lib"
)

type Input struct {
	Number int `json:"num"`
}

type Output struct {
	Output int `json:"output"`
}

func handleRequest(_ context.Context, event json.RawMessage) (Output, error) {
	var input Input
	if err := json.Unmarshal(event, &input); err != nil {
		return Output{}, err
	}

    output := lib.Process(input.Number)

	return Output{Output: output}, nil
}

func main() {
	lambda.Start(handleRequest)
}
```
We make use of the event based lambda functions, for more information on writing lambdas, view the [aws docs](https://docs.aws.amazon.com/lambda/latest/dg/golang-handler.html). If there is an output, it must be an object that can be serialised to JSON.

#### Definition
```json
{
    "id": "task1",
    "type": "function",
    "config": {
        "cloud": "aws",
        "runtime": "go",
        "memory": 128,
        "timeout": 10,
        "handler": "./src/task1"
    },
    "inputs": [{
        "task_id": "task0",
        "output_id": "num"
    }],
    "outputs": [{
        "id": "output",
        "type": "number"
    }]
}
```

## Containers

For AWS Containers we utilise AWS Fargate. Read more about AWS Fargate and its pricing [here](https://aws.amazon.com/fargate/). The creation of a Fargate Container requires the creation of a VPC and ECS Cluster additionally, so it's important to factor these into the cost. 

### File Structure
```
.
├── src
│   ├── Dockerfile
│   ├── lib
│   │   └── lib.go
│   └── main.py
└── workflow.json
```
The file structure inside a container is up to you, this is just an example.

### Definition
```json
{
    "id": "container-task",
    "cloud": "aws",
    "memory": 512,
    "cpu": "256",
    "context": "./src",
    "dockerfile": "./src/Dockerfile"
}
```
In this case, the docker file arg is not required as it as at the root of the context so will be autodected. However, for different use cases the dockerfile can be useful to set.

### CPU + Memory Combinations

The CPU arguement is defined as vCPUs and the memory arg is in MB. There are limited allowed combinations of CPU and memory, view the allowed combinations [here](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definition_parameters.html#task_size)

