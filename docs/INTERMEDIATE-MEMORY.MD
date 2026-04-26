# Intermediate Memory Management

Intermediate memory management is provided through deployment of a bucket and inputs/outputs.

## Bucket

A bucket is provided that can be used however you want. The details for this bucket are given in the input and will be deployed the platform specified in the config.

```json
{
    "bucketName": str,
    "bucketRegion": str,
    "bucketType": str
}
```

These provide all required details in order to access the bucket.

### GCP

For GCP, the credentials to access the container must be configured.

The GCP credentials are supplied under the env `GOOGLE_CREDENTIALS` as base64 encoded JSON object. 

Example usage in Go:
```go
keyJson, err := base64.StdEncoding.DecodeString(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
    panic(err)
}

client, err := storage.NewClient(context.Background(), option.WithAuthCredentialsJSON(option.ServiceAccount, keyJson))
if err != nil {
    panic(err)
}
defer client.Close()

writer := client.Bucket(i.BucketName).Object(i.BucketKey).NewWriter(context.Background())
writer.ContentType = "application/json"

if err := json.NewEncoder(writer).Encode(map[string]string{"message": i.Message}); err != nil {
    panic(err)
}

if err := writer.Close(); err != nil {
    panic(err)
}
```

## Inputs/Outputs

All outputs are stored in memory in the centralised container. These can be accessed in subsequent tasks through the `input` arguement in the task definition.

### Function Inputs

All function inuts are provided as a JSON object into the function request.

### Function Outputs

All function outputs are required to be a JSON object that is returned from the function

### Container Inputs

Inputs to container tasks are provided through environment variables. An environment variable called `INPUTS` will be set, this will be a json object of all inputs provided to the function.

### Container Outptus

Containers don't natively support outputs. To work around this, we utilise the bucket provided in order to record outputs. An additional paramater will be provided to the container inputs called `bucketKey`, this is the key that the output should be written to. If any output is to be provided, it's expected to be read here as a JSON object. 

An example of this can be found in the `simple-scatter` example.