// Package store defines how PipeLens reads and writes pipelines and runs.
//
// The rest of the code depends only on the Store interface, never on a
// concrete implementation. Today we have an in-memory store; on Day 18 we
// add a Tekton-backed store that talks to a real cluster, and nothing that
// uses Store has to change.
package store

import (
	"errors"
	"fmt"

	"github.com/SakshamHere123/PipeLens/api/internal/model"
)

// ErrNotFound is a "sentinel error": a fixed value that callers can check
// with errors.Is(err, store.ErrNotFound), even after it has been wrapped.
var ErrNotFound = errors.New("not found")

// ValidationError is a custom error type for bad input. Callers can get the
// details out with errors.As(err, &vErr).
type ValidationError struct {
	Field  string
	Reason string
}

// Error makes *ValidationError satisfy the built-in error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

// Store is everything PipeLens needs from a storage backend.
// Any type with these methods is a Store; there is no "implements" keyword.
type Store interface {
	ListPipelines() []model.Pipeline
	GetPipeline(name string) (model.Pipeline, error)
	ListRuns(pipelineName string) []model.PipelineRun // "" means all pipelines
	GetRun(name string) (model.PipelineRun, error)
	CreateRun(pipelineName string, params map[string]string) (model.PipelineRun, error)
}
