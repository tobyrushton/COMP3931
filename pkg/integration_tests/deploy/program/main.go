package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
)

func handleRequest(ctx context.Context) {
	fmt.Println("hello world")
}

func main() {
	lambda.Start(handleRequest)
}
