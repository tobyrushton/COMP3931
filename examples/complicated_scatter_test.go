//go:build e2e

package examples_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestComplicatedScatter(t *testing.T) {
	deploy := exec.Command("./workflow", "deploy")
	deploy.Dir = "./complicated-scatter"

	output, err := deploy.CombinedOutput()
	assert.NoError(t, err)
	assert.Contains(t, string(output), "Workflow deployed successfully")

	run := exec.Command("./workflow", "run")
	run.Dir = "./complicated-scatter"

	output, err = run.CombinedOutput()
	assert.NoError(t, err)
	assert.Contains(t, string(output), "Workflow started successfully")

	// should take less than 1 minutes to complete
	time.Sleep(1 * time.Minute)

	// we need to start the web server so we can check the logs of the workflow
	web := exec.Command("./workflow", "web")
	web.Dir = "./complicated-scatter"

	err = web.Start()
	assert.NoError(t, err)

	// wait for server to start
	time.Sleep(5 * time.Second)

	res, err := http.Get("http://localhost:8080/api/invocations")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	defer res.Body.Close()

	var invocations []string
	err = json.NewDecoder(res.Body).Decode(&invocations)
	assert.NoError(t, err)
	assert.Len(t, invocations, 1)

	res, err = http.Get(fmt.Sprintf("http://localhost:8080/api/logs/%s", invocations[0]))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	defer res.Body.Close()

	var logs []map[string]any
	err = json.NewDecoder(res.Body).Decode(&logs)
	assert.NoError(t, err)

	// search for log of the completion of the gather-task
	found := false
	for _, log := range logs {
		if id, ok := log["id"].(string); ok && id == "gather-task" {
			if m, ok := log["message"].(string); ok && m == "finished executing node" {
				if outputs, ok := log["outputs"].(map[string]any); ok {
					if output, ok := outputs["output"]; ok {
						found = true
						assert.Equal(t, 36, int(output.(float64)))
					}
				}
			}
		}
	}
	assert.True(t, found, "did not find log of the completion of the gather-task")

	err = web.Process.Kill()
	assert.NoError(t, err)

	down := exec.Command("./workflow", "down")
	down.Dir = "./complicated-scatter"

	output, err = down.CombinedOutput()
	assert.NoError(t, err)
	assert.Contains(t, string(output), "Workflow torn down successfully")

	remove := exec.Command("./workflow", "remove")
	remove.Dir = "./complicated-scatter"

	output, err = remove.CombinedOutput()
	assert.NoError(t, err)
	assert.Contains(t, string(output), "Stack removed successfully")
}
