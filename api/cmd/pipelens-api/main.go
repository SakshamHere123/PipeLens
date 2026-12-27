// Command pipelens-api will become our REST API server (Day 5).
// For now it prints a summary of the mock data using Day 2 basics.
package main

import (
	"fmt"
	"time"

	"github.com/SakshamHere123/PipeLens/api/internal/mock"
	"github.com/SakshamHere123/PipeLens/api/internal/model"
)

func main() {
	pipelines := mock.Pipelines()
	runs := mock.PipelineRuns(time.Now())

	fmt.Println("=== Pipelines ===")
	for i, p := range pipelines {
		fmt.Printf("%d. %s (%d tasks: %v)\n", i+1, p.Name, len(p.Tasks), p.Tasks)
	}

	fmt.Println("\n=== Runs by status ===")
	counts := countByStatus(runs)
	for _, s := range []model.RunStatus{model.StatusPending, model.StatusRunning, model.StatusSucceeded, model.StatusFailed} {
		fmt.Printf("%-10s %d\n", s, counts[s]) // missing key → 0
	}

	fmt.Println("\n=== Runs of build-and-deploy ===")
	for _, r := range runsForPipeline(runs, "build-and-deploy") {
		fmt.Printf("%-30s %-10s %s\n", r.Name, r.Status, durationText(r))
	}

	if p, ok := findPipeline(pipelines, "unit-tests"); ok {
		fmt.Printf("\nFound %q with params %v\n", p.Name, p.Params)
	}
	if _, ok := findPipeline(pipelines, "does-not-exist"); !ok {
		fmt.Println("Pipeline \"does-not-exist\" not found (as expected)")
	}

	total, avg := runStats(runs)
	fmt.Printf("\nFinished runs: %d, average duration: %s\n", total, avg)
}

func countByStatus(runs []model.PipelineRun) map[model.RunStatus]int {
	counts := make(map[model.RunStatus]int)
	for _, r := range runs {
		counts[r.Status]++
	}
	return counts
}

func runsForPipeline(runs []model.PipelineRun, pipelineName string) []model.PipelineRun {
	var result []model.PipelineRun // nil slice: append still works
	for _, r := range runs {
		if r.PipelineName == pipelineName {
			result = append(result, r)
		}
	}
	return result
}

func findPipeline(pipelines []model.Pipeline, name string) (model.Pipeline, bool) {
	for _, p := range pipelines {
		if p.Name == name {
			return p, true
		}
	}
	return model.Pipeline{}, false
}

func runStats(runs []model.PipelineRun) (int, time.Duration) {
	var total time.Duration
	finished := 0
	for _, r := range runs {
		switch r.Status {
		case model.StatusSucceeded, model.StatusFailed:
			total += r.Duration
			finished++
		}
	}
	if finished == 0 {
		return 0, 0
	}
	return finished, total / time.Duration(finished)
}

func durationText(r model.PipelineRun) string {
	if r.Status == model.StatusRunning {
		return "still running…"
	}
	return r.Duration.String()
}
