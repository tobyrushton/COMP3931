package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"

	"cloud.google.com/go/storage"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"google.golang.org/api/option"
)

type Inputs struct {
	Message      string `json:"message"`
	BucketRegion string `json:"bucketRegion"`
	BucketName   string `json:"bucketName"`
	BucketKey    string `json:"bucketKey"`
	BucketType   string `json:"bucketType"`
}

func main() {
	rawInputs := os.Getenv("INPUTS")
	if rawInputs == "" {
		os.Exit(0)
	}

	var i Inputs
	err := json.Unmarshal([]byte(rawInputs), &i)
	if err != nil {
		panic(err)
	}

	switch i.BucketType {
	case "aws":
		cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(i.BucketRegion))
		if err != nil {
			panic(err)
		}

		jsonBytes, err := json.Marshal(map[string]string{"message": i.Message})

		client := s3.NewFromConfig(cfg)
		_, err = client.PutObject(context.Background(), &s3.PutObjectInput{
			Bucket:      aws.String(i.BucketName),
			Key:         aws.String(i.BucketKey),
			Body:        bytes.NewReader(jsonBytes),
			ContentType: aws.String("application/json"),
		})
		if err != nil {
			panic(err)
		}
	case "gcp":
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
	}
}
