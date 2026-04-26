# Commands

The cli provided has all commands required to deploy, run and monitor the workflow.

## Contents
- [Deploy](#deploy)
- [Down](#down)
- [Refresh](#refresh)
- [Cancel](#cancel)
- [Remove](#remove)
- [Run](#run)
- [Web](#web)

## Deploy

### Usage
```
./workflow deploy --stack=example
```

### Description

This command is reponsible for the deployment of the application. 

This can take a while, particularly if you have a large amount of containers to deploy.

### Flags

| Flag  | Default | Description
| ----- | ------- | -----------
| stack | default | The name of the stack that should be deployed, there can be multiple per project for different deployments

## Down

### Usage
```
./workflow down --stack=example
```

### Description

This command removes your workflow from the cloud. 

### Flags

| Flag  | Default | Description
| ----- | ------- | -----------
| stack | default | The name of the stack that should be deployed, there can be multiple per project for different deployments

## Cancel

### Usage
```
./workflow cancel --stack=example
```

### Description

This command cancels a deployment. This is generally required if a deployment is interrupted. 

### Flags

| Flag  | Default | Description
| ----- | ------- | -----------
| stack | default | The name of the stack that should be deployed, there can be multiple per project for different deployments

## Refresh

### Usage
```
./workflow refresh --stack=example
```

### Description

This command refreshes your cloud resources. This is useful if you have made manual changes to them and the workflow needs to be updated. 

### Flags

| Flag  | Default | Description
| ----- | ------- | -----------
| stack | default | The name of the stack that should be deployed, there can be multiple per project for different deployments

## Remove

### Usage
```
./workflow remove --stack=example
```

### Description

This command removes all history of your deployment. This is useful when you want to fully erase a deployment.

### Flags

| Flag  | Default | Description
| ----- | ------- | -----------
| stack | default | The name of the stack that should be deployed, there can be multiple per project for different deployments

## Run

### Usage
```
./workflow run --stack=example
```

### Description

This command starts the workflow.

### Flags

| Flag  | Default | Description
| ----- | ------- | -----------
| stack | default | The name of the stack that should be deployed, there can be multiple per project for different deployments

## Web

### Usage
```
./workflow web --stack=example
```

### Description

This command starts UI to view and monitor the workflow. It launches on http://localhost:8080.

### Flags

| Flag  | Default | Description
| ----- | ------- | -----------
| stack | default | The name of the stack that should be deployed, there can be multiple per project for different deployments