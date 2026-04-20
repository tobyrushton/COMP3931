package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
)

type Input struct {
	Item int `json:"item"`
}

type Output struct {
	Item int `json:"item"`
}

func handleRequest(_ context.Context, event json.RawMessage) (Output, error) {
	fmt.Println("Handler started")
	fmt.Println("Input:", string(event))

	var input Input
	if err := json.Unmarshal(event, &input); err != nil {
		return Output{}, err
	}

	return Output{Item: input.Item + 1}, nil
}

func main() {
	lambda.Start(handleRequest)
}
