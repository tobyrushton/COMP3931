# Simple Scatter

This demo shows how to use a scatter with a follow after and a gather.

## Flow
This diagram represents the outputs of each stage.
```
start-task:      [1,1,1]
                  / | \
                 /  |  \
scatter-task:  [2] [2] [2]
                |   |   |
                |   |   |
follow-task:   [3] [3] [3]
                \   |   /
                 \  |  /
gather-task:       [9]
```
The start task spawns the array, while the scatter and follow tasks add 1 to their input in the chain, the gather tasks then sums the result.

## Deployment

### Prerequisites
- cli binary installed
- aws cli with credentials set up
- gcloud cli with credentials set up
- clone this folder

### Deploy
To deploy the workflow to the cloud
```bash
./workflow deploy
```

### Run 
To start the workflow
```bash
./workflow run
```

### Down
To remove the cloud resources
```bash
./workflow down
```