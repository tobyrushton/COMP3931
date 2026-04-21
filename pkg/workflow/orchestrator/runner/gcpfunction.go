package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/task"
)

type GCPFunctionRunner struct {
	url string
}

func NewGCPFunctionRunner(task *task.Task, projectName, stackName string) (*GCPFunctionRunner, error) {
	u, ok := task.GetOutput(fmt.Sprintf("%s-%s-%s-url", projectName, stackName, task.Id))
	if !ok {
		return nil, fmt.Errorf("output not found for task %s", task.Id)
	}

	url, ok := u.(string)
	if !ok {
		return nil, fmt.Errorf("output for task %s is not a string", task.Id)
	}

	return &GCPFunctionRunner{url: url}, nil
}

func (r *GCPFunctionRunner) Run(ctx context.Context, inputs map[string]any) (map[string]any, error) {
	var inputBody io.Reader
	if inputs != nil {
		payload, err := json.Marshal(inputs)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal input: %w", err)
		}
		inputBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(http.MethodPost, r.url, inputBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to invoke GCP function: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GCP function returned non-OK status: %s", res.Status)
	}
	defer res.Body.Close()

	result := make(map[string]any)
	json.NewDecoder(res.Body).Decode(&result)

	return result, nil
}
