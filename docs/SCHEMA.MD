# Workflow Schema

This file is defined in the root of your project and contains the definition for your workflow.

## Workflow
```json
{
    "id": str,
    "config": WorkflowConfig,
    "tasks": Task[],
}
```

### Properties
- **id**: this is the name of the workflow.
- **tasks**: an array of all the tasks to be completed in the workflow. See [Task](#task)
- **config**: the configuration of the workflow. See [WorkflowConfig](#worfklow-config)

## Workflow Config
```json
{
    "region": Map<str, str>
    "bucket": "aws" |"gcp",
    "container": WorkflowContainerConfig
}
```

### Properties
- **region**: the region that the workflow should be deployed to for each cloud platform.
- **bucket**: an enum representing the cloud platform that the bucket associated with the workflow should be deployed to.
- **config**: the configuration of the container that will run the workflow. See [WorkflowContainerConfig](#workflow-container-config)

## Workflow Container Config
```json
{
    "cpu": str,
    "cloud": "aws" | "gcp",
    "memory": int
}
```

### Properties
- **cpu**: the amount of vCPU to assign to assign to the container.
- **cloud**: an enum representing the cloud provider to deploy the container to.
- **memory**: how much memory should be assigned to the container in MB.

## Task
```json
{
    "id": str,
    "type": "function" | "container",
    "config": FunctionConfig | ContainerConfig,
    "outputs": TaskOutput[],
    "input": TaskInput[]
}
```

### Properties
- **id**: unique id for each task.
- **type**: an enum representing what type the task is.
- **config**: the deployment configuration of the task which should correspond to the type of of task. See [FunctionConfig](#function-config) and [ContainerConfig](#container-config)
- **outputs** *(optional)*: an array of the outputs of the task. See [TaskOutput](#task-output)
- **inputs** *(optional)*: an array of the inputs of the task. See [Taskinput](#task-input)

## Task Output
```json
{
    "id": str,
    "type": "array" | "object" | "string" |"integer" | "float" | "boolean"
}
```

### Properties
- **id**: the unique id of the output.
- **type**: an enum representing the data type of a task.

## Task Input
```json
{
    "task_id": str,
    "output_id": str
}
```

### Properties
- **task_id**: the unique id of the prior task that the input should be from.
- **output_id**: the unique id of the output from the task that should be inputted.

## Function Config
```json
{
    "cloud": "aws" | "gcp",
    "memory": int,
    "runtime": enum,
    "handler": str,
    "timeout" int,
    "successors": str[],
    "scatter": Scatter,
    "start": bool, 
}
```

### Properties
- **cloud**: an enum representing what cloud platform to deploy the function to.
- **memory**: the amount of memory that should be provisioned to the function, measured in MB.
- **runtime**: the runtime of the function, see allowed supported [runtimes](#runtimes) for different cloud platforms.
- **timeout**: the timeout length of the function in seconds, see supported [timeouts](#timeouts) for different cloud platforms.
- **successors** *(optional)*: a list of task ids that should succeed the task. 
- **scatter** *(optional)*: the scatter configuration for the task. See [Scatter](#scatter)
- **start** *(optional)*: a boolean representing if the task is the start of the workflow, only one function can start.

### Runtimes

Supported runtimes for different cloud platforms:
- **aws**: `nodejs24.x`, `nodejs22.x`, `nodejs20.x`, `python3.14`, `python3.13`, `python3.12`, `python3.11`, `python3.10`, `go`
- **gcp**: `nodejs24`, `nodejs22`, `nodejs20`, `python314`, `python314`, `python313`, `python312`, `python311`, `python310`, `go126`, `go125`, `go124`, `go123`, `go122`, `go121`, `go120`

### Timeouts

Supported timeout ranges for different cloud platforms:
- **aws**: `1-900`
- **gcp**: `1-3600`

## Container Config
```json
{
    "cloud": "aws" | "gcp",
    "memory": int,
    "cpu": str,
    "context": str,
    "dockerfile": str,
    "successors": str[],
    "scatter": Scatter,
    "start": bool,  
}
```

### Properties
- **cloud**: an enum representing what cloud platform to deploy the container to.
- **memory**: the amount of memory that should be provisioned to the container, measured in MB.
- **cpu**: CPU resources to allocate for the container.
- **context**: the path to the context for the container build.
- **dockerfile** *(optional)*: the path to the dockerfile for the build, if omitted will use Dockerfile found at the context path. 
- **successors** *(optional)*: a list of task ids that should succeed the task. 
- **scatter** *(optional)*: the scatter configuration for the task. See [Scatter](#scatter)
- **start** *(optional)*: a boolean representing if the task is the start of the workflow, only one function can start.

## Scatter
```json
{
    "task_id": str,
    "output_id": str
}
```

### Properties
- **task_id**: this is the task that contains the output this task will scatter based on.
- **output_id**: the attribute inside the outputs of the task defined in task_id that will be.

## Task Outputs
```json
{
    "id": str,
    "type": "array" | "object" | "string" | "integer" | "float" | "boolean"
}
```

### Properties
- **id**: the identifier of the listed output
- **type**: an enum representing the data type of the output.