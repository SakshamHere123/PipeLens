// Command pipelens-api will become our REST API server (Day 5).
// For now it exercises the Store with the mock data.
package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/SakshamHere123/PipeLens/api/internal/mock"
	"github.com/SakshamHere123/PipeLens/api/internal/model"
	"github.com/SakshamHere123/PipeLens/api/internal/store"
)

func main() {
	var s store.Store = store.NewMemoryStore(mock.Pipelines(), mock.PipelineRuns(time.Now()), time.Now)

	printSummary(s)

	fmt.Println("\n=== Creating runs ===")
	run, err := s.CreateRun("build-and-deploy", map[string]string{"revision": "feature-ui"})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("created %s with params %v\n", run.Name, run.Params)

	_, err = s.CreateRun("does-not-exist", nil)
	if errors.Is(err, store.ErrNotFound) {
		fmt.Println("expected error:", err)
	}

	_, err = s.CreateRun("unit-tests", map[string]string{"colour": "blue"})
	var vErr *store.ValidationError
	if errors.As(err, &vErr) {
		fmt.Printf("expected validation error on field %q: %v\n", vErr.Field, err)
	}
}

// printSummary accepts the Store interface, not *MemoryStore.
// It will work unchanged with the Tekton-backed store we write later.
func printSummary(s store.Store) {
	fmt.Println("=== Pipelines ===")
	for i, p := range s.ListPipelines() {
		fmt.Printf("%d. %s (%d tasks: %v)\n", i+1, p.Name, len(p.Tasks), p.Tasks)
	}

	fmt.Println("\n=== Runs (newest first) ===")
	for _, r := range s.ListRuns("") {
		fmt.Printf("%-30s %-10s %s\n", r.Name, r.Status, durationText(r))
	}
}

func durationText(r model.PipelineRun) string {
	switch {
	case r.IsFinished():
		return r.Duration.String()
	case r.Status == model.StatusPending:
		return "waiting to start…"
	default:
		return "still running…"
	}
}
