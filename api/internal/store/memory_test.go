package store

import (
	"errors"
	"testing"
	"time"

	"github.com/SakshamHere123/PipeLens/api/internal/mock"
	"github.com/SakshamHere123/PipeLens/api/internal/model"
)

// fixedNow is a fake clock: tests always see the same time.
var fixedNow = time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

// newTestStore is a test helper that builds a store filled with mock data.
func newTestStore(t *testing.T) *MemoryStore {
	t.Helper() // failures are reported at the caller's line, not here
	return NewMemoryStore(mock.Pipelines(), mock.PipelineRuns(fixedNow), func() time.Time { return fixedNow })
}

func TestListPipelinesSortedByName(t *testing.T) {
	s := newTestStore(t)
	got := s.ListPipelines()

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got)) // Fatalf stops this test
	}
	if got[0].Name != "build-and-deploy" || got[1].Name != "unit-tests" {
		t.Errorf("order = [%s %s], want [build-and-deploy unit-tests]", got[0].Name, got[1].Name)
	}
}

// A table-driven test: one table of cases, one loop, t.Run per case.
// This is the standard style in Kubernetes and Tekton.
func TestGetPipeline(t *testing.T) {
	s := newTestStore(t)

	tests := []struct {
		name     string
		pipeline string
		wantErr  error
	}{
		{name: "exists", pipeline: "unit-tests", wantErr: nil},
		{name: "missing", pipeline: "nope", wantErr: ErrNotFound},
		{name: "empty name", pipeline: "", wantErr: ErrNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := s.GetPipeline(tc.pipeline)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if err == nil && p.Name != tc.pipeline {
				t.Errorf("Name = %q, want %q", p.Name, tc.pipeline)
			}
		})
	}
}

func TestListRuns(t *testing.T) {
	s := newTestStore(t)

	tests := []struct {
		name      string
		pipeline  string
		wantCount int
		wantFirst string // newest run should come first
	}{
		{"all runs", "", 4, "build-and-deploy-run-z3z3z"},
		{"one pipeline", "build-and-deploy", 3, "build-and-deploy-run-z3z3z"},
		{"other pipeline", "unit-tests", 1, "unit-tests-run-a1b2c"},
		{"unknown pipeline", "nope", 0, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := s.ListRuns(tc.pipeline)
			if len(got) != tc.wantCount {
				t.Fatalf("len = %d, want %d", len(got), tc.wantCount)
			}
			if tc.wantCount > 0 && got[0].Name != tc.wantFirst {
				t.Errorf("first = %q, want %q", got[0].Name, tc.wantFirst)
			}
		})
	}
}

func TestCreateRun(t *testing.T) {
	tests := []struct {
		name       string
		pipeline   string
		params     map[string]string
		wantErr    error // checked with errors.Is
		wantVErr   bool  // expect a *ValidationError (checked with errors.As)
		wantParams map[string]string
	}{
		{
			name:       "defaults used when no params given",
			pipeline:   "build-and-deploy",
			params:     nil,
			wantParams: map[string]string{"repo-url": "https://github.com/SakshamHere123/PipeLens", "revision": "main"},
		},
		{
			name:       "given param overrides default",
			pipeline:   "build-and-deploy",
			params:     map[string]string{"revision": "feature-x"},
			wantParams: map[string]string{"repo-url": "https://github.com/SakshamHere123/PipeLens", "revision": "feature-x"},
		},
		{
			name:     "unknown pipeline",
			pipeline: "nope",
			wantErr:  ErrNotFound,
		},
		{
			name:     "undeclared param is rejected",
			pipeline: "unit-tests",
			params:   map[string]string{"colour": "blue"},
			wantVErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestStore(t) // fresh store per case: cases don't affect each other
			run, err := s.CreateRun(tc.pipeline, tc.params)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if tc.wantVErr {
				var vErr *ValidationError
				if !errors.As(err, &vErr) {
					t.Fatalf("err = %v, want *ValidationError", err)
				}
				if vErr.Field != "params.colour" {
					t.Errorf("Field = %q, want params.colour", vErr.Field)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if run.Status != model.StatusPending {
				t.Errorf("Status = %s, want Pending", run.Status)
			}
			if !run.StartedAt.Equal(fixedNow) {
				t.Errorf("StartedAt = %v, want %v", run.StartedAt, fixedNow)
			}
			for k, want := range tc.wantParams {
				if run.Params[k] != want {
					t.Errorf("Params[%s] = %q, want %q", k, run.Params[k], want)
				}
			}
			if _, err := s.GetRun(run.Name); err != nil {
				t.Errorf("created run not stored: %v", err)
			}
		})
	}
}

func TestCreateRunNamesAreUnique(t *testing.T) {
	s := newTestStore(t)
	r1, _ := s.CreateRun("unit-tests", nil)
	r2, _ := s.CreateRun("unit-tests", nil)
	if r1.Name == r2.Name {
		t.Errorf("both runs are named %q", r1.Name)
	}
}

// Proves DeepCopy works: changing what we got back must not change the store.
func TestGetRunReturnsACopy(t *testing.T) {
	s := newTestStore(t)
	r, _ := s.GetRun("unit-tests-run-a1b2c")
	r.Params["revision"] = "hacked"

	again, _ := s.GetRun("unit-tests-run-a1b2c")
	if again.Params["revision"] != "main" {
		t.Errorf("store was modified through a returned value: revision = %q", again.Params["revision"])
	}
}

func TestFilter(t *testing.T) {
	got := filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 })
	want := []int{2, 4, 6}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}
