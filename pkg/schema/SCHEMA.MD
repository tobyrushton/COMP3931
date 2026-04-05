# Workflow Schema

This file is defined in the root of your project and contains the definition for your workflow.

## Workflow
```json
{
    "id": str,
    "tasks": [
        ...
        ...
        ...
    ]
}
```

### Properties
- **id**: this is the name of the workflow
- **tasks**: an array of all the tasks to be completed in the workflow

## Tasks
```json
{
    "id": str,
    "config": {
        "type": "function" | "container",
        "path": str,
        "successors": string[],
        "scatter": {
            "task_id": str,
            "output_id": str
        },
        "start": bool,
        "cloud": "aws"
    },
    "outputs": [{
        "id": str,
        "type": "array" | "object" | "string" | "integer" | "float" | "boolean"
    }, ...]
}
```

### Properties
- **id**: unique id for each task.
- **config**: object containing the configuration details for the task:
    - **type**: an enum of what type of serverless deployment the task should use, either a function or container.
    - **path**: the path in the current directory that the task is located. For a container this is the path of the Dockerfile, for a function this is the path of the entry point.
    - **successors**: this is a list of all of the tasks that depend on this one to start.
    - **scatter**: definition of how the task should scatter.
        - **task_id**: this is the task that contains the output this task will scatter based on
        - **output_id**: the attribute inside the outputs of the task defined in task_id that will be scattered based on. The type of the output must be an array.
    - **start**: boolean that signifies wether this task is the start or not.
    - **cloud**: an enum of what cloud provider the task should be deployed to.
    - **runtime**: an enum of what runtime the task requires.
- **outputs**: a list of all the outputs of a task
    - **id**: the identifier of the listed output
    - **type**: an enum representing the data type of the output.