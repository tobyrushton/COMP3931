# GCP

## Functions

For GCP functions we utilise HTTP based Cloud Run Functions. Read more about GCP Cloud Run Functions and their pricing [here](https://cloud.google.com/functions).

Currently for GCP functions, we support Python, NodeJS and Golang.

### Python

#### File Structure
```
.
├── src
│   └── task1
│       ├── main.py
│       ├── lib
│       │   ├── __init__.py
│       │   └── lib.py
│       └── requirements.txt
└── workflow.json
```
A requirements.txt must be located inside the same directory as the handler. Any subsequent imports must be children of the handler directory. The file containing the function must be called `main.py`

#### Handler
```python
# main.py

import functions_framework
import lib

@functions_framework.http
def process_item(request):
    inputs = request.get_json()  
    num = inputs["num"]

    output = lib.process(num)

    return {
        "output": output
    }
```
If there is an output, it must be a JSON object that is serialised. Any inputs to the function will be passed as JSON. For more on writing Cloud Run Functions in python, view the docs [here](https://docs.cloud.google.com/run/docs/write-functions#python)

#### Definition
```json
{
    "id": "task1",
    "type": "function",
    "config": {
        "cloud": "gcp",
        "runtime": "python314",
        "memory": 128,
        "timeout": 10,
        "handler": "./src/task1/process_item"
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
│       ├── index.js
│       ├── lib
│       │   └── lib.js
│       └── package.json
└── workflow.json
```
A package.json file must be located inside the project, however this does not have to be inside the same directory as the handler, it can be in a parent directory. Any subsequent imports must be children of the handler directory. The file that contains the handler must be called `index.js`.

#### Handler
```javascript
// index.js

import { http } from '@google-cloud/functions-framework'
import { process } from "./lib/lib.js"


http('Task1Handler', (req, res) => {
    const item = req.body['item']
    const output = process() 

    res.send({ item: item + 1 })
})
```
Any inputs will be parsed as JSON into the request body. Any response must be returned as a JSON serialisable object. For more on writing Cloud Functions in Node, see the docs [here](https://docs.cloud.google.com/run/docs/write-functions#node.js_1)

#### Definition
```json
{
    "id": "task1",
    "type": "function",
    "config": {
        "cloud": "gcp",
        "runtime": "nodejs24",
        "memory": 128,
        "timeout": 10,
        "handler": "./src/task1/Task1Handler"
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
│   └── task1
│       ├── handler.go
│       └── lib
│           └── handler.go
└── workflow.json
```

#### Handler
```go
package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	_ "github.com/GoogleCloudPlatform/functions-framework-go/funcframework"
	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
    "your-package/lib"
)

type Event struct {
	Number int `json:"num"`
}

type Output struct {
    Output int `json:"output"`
}

func init() {
	functions.HTTP("HelloWorld", helloWorld)
}

func helloWorld(w http.ResponseWriter, r *http.Request) {
	var event Event
	err := json.NewDecoder(r.Body).Decode(&event)

    output := Output{
        Output: lib.Process(num)
    }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(output)
}
```
It's important that your file is not called `main.go` and that the package name is not main. The inputs are passed as JSON objects to the body of the request and the response should be encoded as JSON. For more on writing Cloud Functions in Go, see the docs [here](https://docs.cloud.google.com/run/docs/write-functions#go_1)


#### Definition
```json
{
    "id": "task1",
    "type": "function",
    "config": {
        "cloud": "gcp",
        "runtime": "go126",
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

For containers on GCP, we use Cloud Run Jobs. This allows us to invoke containers on demand. Read more about Cloud Run Jobs and pricing [here](https://cloud.google.com/run)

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
    "cloud": "gcp",
    "memory": 1024,
    "cpu": "1",
    "context": "./src",
    "dockerfile": "./src/Dockerfile"
}
```
In this case, the docker file arg is not required as it as at the root of the context so will be autodected. However, for different use cases the dockerfile can be useful to set.

### CPU + Memory Combinations

The CPU arguement is defined as vCPUs and the memory arg is in MB. There are limited allowed combinations of CPU and memory, view the allowed combinations [here](https://docs.cloud.google.com/run/docs/configuring/services/cpu)