package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
)

// incredibly basic lambda handler to test our bundler and registry
func handleRequest(ctx context.Context) {
	fmt.Println("hello world")
}

func main() {
	lambda.Start(handleRequest)
}
