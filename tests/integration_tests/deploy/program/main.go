package main

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-lambda-go/lambda"
)

type Input struct {
	Message string `json:"message"`
}

func handleRequest(_ context.Context, event json.RawMessage) (any, error) {
	var input Input
	if err := json.Unmarshal(event, &input); err != nil {
		return nil, err
	}
	if input.Message == "" {
		return "Hello, World!", nil
	}

	return event, nil
}

func main() {
	lambda.Start(handleRequest)
}
