package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Inputs struct {
	Item         []int  `json:"item"`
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

	sum := 0
	for _, item := range i.Item {
		sum += item
	}

	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(i.BucketRegion))
	if err != nil {
		panic(err)
	}

	jsonBytes, err := json.Marshal(map[string]any{"item": sum})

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
}
