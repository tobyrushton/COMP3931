# Directed Acyclical Graph

We use a DAG (Directed Acyclic Graph) in order to represent the workflow.

The workflow must conform to the following:
- One start node
- No cycles
- All nodes must be reachable from the start node

## Scatters

A scatter is when the workflow branches based on an output of a prior step. This is generally useful for when a step produces an array of results that all must be computed in parallel.

A scatter is defined in the task config and should look like this:
```json
"scatter": {
    "task_id": "task1",
    "output_id": "combinations"
}
```
**Note**: The output must be an array in order for a scatter to be valid.

When a task has been scattered, the scatter task will automatically receive one element of the parent array under the input id `item`. No other input set up is needed to receive the element.

For more examples check out the full `simple-scatter` and `complicated-scatter` examples provided.

## Follow

After a scatter has been completed, there might be follow up work to continue that branch of the workflow. This is defined as a follow task.

A follow task should look like this: 
```json
"follow": "task2" 
```
The task must follow from a scatter task, no input will be automatically received so it is still needed to be configured.

**Note**: Follow tasks can only receive inputs from their branch.

## Gather

After scatter/follow branches are created, they can be collected. Collection is done automatically and no additional configuration is required. 

When receiving an input from the scatters/follows the input will be parsed as an array of all outputs from the given branch that is requested in the config.

For more examples check out the full `simple-scatter` and `complicated-scatter` examples provided.