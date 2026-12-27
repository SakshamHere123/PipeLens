// Package mock provides fake data until we connect to a real cluster.
package mock

import (
	"time"

	"github.com/SakshamHere123/PipeLens/api/internal/model"
)

func Pipelines() []model.Pipeline {
	return []model.Pipeline{
		{
			Name:      "build-and-deploy",
			Namespace: "pipelens",
			Tasks:     []string{"git-clone", "go-test", "buildah", "deploy"},
			Params: []model.Param{
				{Name: "repo-url", Default: "https://github.com/SakshamHere123/PipeLens"},
				{Name: "revision", Default: "main"},
			},
			Labels: map[string]string{"app": "pipelens", "team": "pipelines"},
		},
		{
			Name:      "unit-tests",
			Namespace: "pipelens",
			Tasks:     []string{"git-clone", "go-test"},
			Params:    []model.Param{{Name: "revision", Default: "main"}},
			Labels:    map[string]string{"app": "pipelens"},
		},
	}
}

// PipelineRuns takes `now` as input so the output is predictable (easy to test later).
func PipelineRuns(now time.Time) []model.PipelineRun {
	return []model.PipelineRun{
		{Name: "build-and-deploy-run-x7k2p", PipelineName: "build-and-deploy", Namespace: "pipelens",
			Status: model.StatusSucceeded, Params: map[string]string{"revision": "main"},
			StartedAt: now.Add(-2 * time.Hour), Duration: 3*time.Minute + 12*time.Second},
		{Name: "build-and-deploy-run-q9w4m", PipelineName: "build-and-deploy", Namespace: "pipelens",
			Status: model.StatusFailed, Params: map[string]string{"revision": "feature-ui"},
			StartedAt: now.Add(-1 * time.Hour), Duration: 48 * time.Second},
		{Name: "unit-tests-run-a1b2c", PipelineName: "unit-tests", Namespace: "pipelens",
			Status: model.StatusSucceeded, Params: map[string]string{"revision": "main"},
			StartedAt: now.Add(-30 * time.Minute), Duration: 55 * time.Second},
		{Name: "build-and-deploy-run-z3z3z", PipelineName: "build-and-deploy", Namespace: "pipelens",
			Status: model.StatusRunning, Params: map[string]string{"revision": "main"},
			StartedAt: now.Add(-1 * time.Minute)},
	}
}
