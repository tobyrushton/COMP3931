package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
)

type Input struct {
	Message string `json:"message"`
}

func handleRequest(_ context.Context, event json.RawMessage) (any, error) {
	if len(event) > 0 {
		var input Input
		if err := json.Unmarshal(event, &input); err != nil {
			return "", err
		}
		fmt.Println(input.Message)

		return event, nil
	}
	return "Hello, World!", nil
}

func main() {
	lambda.Start(handleRequest)
}
