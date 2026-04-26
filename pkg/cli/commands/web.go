//go:build web
// +build web

package commands

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"sort"
	"time"

	"github.com/spf13/cobra"
	"github.com/tobyrushton/COMP3931/pkg/cli/app"
	"github.com/tobyrushton/COMP3931/pkg/workflow/deploy"
	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
)

//go:embed web/*
var web embed.FS

func NewWebCmd(getApp func() *app.App) *cobra.Command {
	var stackName string

	cmd := &cobra.Command{
		Use:   "web",
		Short: "Start the web based UI for the workflow engine",
		RunE: func(cmd *cobra.Command, args []string) error {
			a := getApp()
			if a == nil {
				return nil
			}

			ctx := cmd.Context()

			s, err := a.GetStack(ctx, stackName)
			if err != nil {
				return err
			}

			wf := a.GetWorkflow()

			outputs, err := s.GetOutputs(ctx)
			if err != nil {
				return err
			}

			b, err := deploy.NewBucketOutput(outputs, wf.Config.Bucket, wf.Config.Region[wf.Config.Bucket])
			if err != nil {
				return err
			}

			bucket, err := bucket.NewBucket(ctx, b.Platform, b.Name, b.Region)
			if err != nil {
				return err
			}

			mux := http.NewServeMux()

			mux.HandleFunc("/api/invocations", func(w http.ResponseWriter, r *http.Request) {
				invokes, err := bucket.GetInvokations(ctx, stackName)
				if err != nil {
					http.Error(w, "Failed to get invocations", http.StatusInternalServerError)
					return
				}

				sort.Sort(sort.Reverse(sort.StringSlice(invokes)))

				w.Header().Set("Content-Type", "application/json")

				if err := json.NewEncoder(w).Encode(invokes); err != nil {
					http.Error(w, "Failed to encode response", http.StatusInternalServerError)
					return
				}
			})

			mux.HandleFunc("/api/logs/", func(w http.ResponseWriter, r *http.Request) {
				invocationId := r.URL.Path[len("/api/logs/"):]

				logs, err := bucket.GetLogs(ctx, stackName, invocationId)
				if err != nil {
					http.Error(w, "Failed to get logs", http.StatusInternalServerError)
					return
				}

				sort.Slice(logs, func(i, j int) bool {
					timeA, _ := time.Parse(logs[i]["timestamp"].(string), time.RFC3339Nano)
					timeB, _ := time.Parse(logs[j]["timestamp"].(string), time.RFC3339Nano)
					return timeA.Before(timeB)
				})

				w.Header().Set("Content-Type", "application/json")

				if err := json.NewEncoder(w).Encode(logs); err != nil {
					http.Error(w, "Failed to encode response", http.StatusInternalServerError)
					return
				}
			})

			mux.HandleFunc("/api/schema", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				if err := json.NewEncoder(w).Encode(wf); err != nil {
					http.Error(w, "Failed to encode response", http.StatusInternalServerError)
					return
				}
			})

			static, err := fs.Sub(web, "web")
			if err != nil {
				return err
			}
			mux.Handle("/", http.FileServer(http.FS(static)))

			return http.ListenAndServe(":8080", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Access-Control-Allow-Origin", "http://localhost:4321")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusOK)
					return
				}

				mux.ServeHTTP(w, r)
			}))
		},
	}

	cmd.Flags().StringVarP(&stackName, "stack", "s", "default", "Name of the stack to deploy")
	return cmd
}
