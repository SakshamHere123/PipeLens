package store

import (
	"errors"
	"fmt"

	"github.com/SakshamHere123/PipeLens/api/internal/model"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

type Store interface {
	ListPipelines() []model.Pipeline
	GetPipeline(name string) (model.Pipeline, error)
	ListRuns(pipelineName string) []model.PipelineRun // "" means all pipelines
	GetRun(name string) (model.PipelineRun, error)
	CreateRun(pipelineName string, params map[string]string) (model.PipelineRun, error)
}
