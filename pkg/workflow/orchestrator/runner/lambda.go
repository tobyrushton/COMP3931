package runner

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

type LambdaRunner struct {
	arn    string
	region string
}

func NewLambdaRunner(task *task.Task, projectName, stackName, region string) (*LambdaRunner, error) {
	arn, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}
	arnStr, ok := arn.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}
	return &LambdaRunner{arn: arnStr, region: region}, nil
}

func (r *LambdaRunner) Run(ctx context.Context, inputs map[string]any) (map[string]any, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(r.region))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := lambda.NewFromConfig(cfg)

	input := &lambda.InvokeInput{
		FunctionName: &r.arn,
	}

	if inputs != nil {
		payload, err := json.Marshal(inputs)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal input: %w", err)
		}
		input.Payload = payload
	}
	res, err := client.Invoke(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to invoke Lambda function: %w", err)
	}

	result := make(map[string]any)
	json.Unmarshal(res.Payload, &result)

	return result, nil
}
