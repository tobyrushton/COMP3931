# Complicated Scatter

This demo shows how to use a scatter with a follow that has an additional dependency.

## Flow
This diagram represents the outputs of each stage.
```
start-task:      [1,1,1]
                  / | \
                 /  |  \
scatter-task:  [2] [2] [2]
                |   |   |
                |   |   |
follow-task:   [12][12][12] ------- [10] :addition-task
                \   |   /
                 \  |  /
gather-task:       [36]
```
The start task spawns the array, while the scatter tasks add 1 to the input, 
the follow task then takes an addition variable from the addition task and adds it to the result.
The gather task then sums all results.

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