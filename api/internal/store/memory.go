package store

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/SakshamHere123/PipeLens/api/internal/model"
)

// MemoryStore keeps everything in maps in memory. Data is lost on restart.
// It is NOT safe for use from several goroutines yet; we fix that on Day 4.
type MemoryStore struct {
	pipelines map[string]model.Pipeline    // key: pipeline name
	runs      map[string]model.PipelineRun // key: run name
	now       func() time.Time             // injected clock, so tests can control time
	counter   int                          // used to build unique run names
}

// Compile-time check: the build fails if *MemoryStore stops satisfying Store.
var _ Store = (*MemoryStore)(nil)

// NewMemoryStore is a constructor: Go has no classes, so a New... function
// is the convention for creating a ready-to-use value.
func NewMemoryStore(pipelines []model.Pipeline, runs []model.PipelineRun, now func() time.Time) *MemoryStore {
	s := &MemoryStore{
		pipelines: make(map[string]model.Pipeline, len(pipelines)),
		runs:      make(map[string]model.PipelineRun, len(runs)),
		now:       now,
	}
	for _, p := range pipelines {
		s.pipelines[p.Name] = p.DeepCopy()
	}
	for _, r := range runs {
		s.runs[r.Name] = r.DeepCopy()
	}
	return s
}

// ListPipelines returns all pipelines sorted by name.
// Map iteration order is random, so we sort to get stable output.
func (s *MemoryStore) ListPipelines() []model.Pipeline {
	out := make([]model.Pipeline, 0, len(s.pipelines))
	for _, p := range s.pipelines {
		out = append(out, p.DeepCopy())
	}
	slices.SortFunc(out, func(a, b model.Pipeline) int {
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

// GetPipeline returns one pipeline, or an error wrapping ErrNotFound.
func (s *MemoryStore) GetPipeline(name string) (model.Pipeline, error) {
	p, ok := s.pipelines[name]
	if !ok {
		// %w wraps ErrNotFound: the message gets context, and
		// errors.Is(err, ErrNotFound) still returns true.
		return model.Pipeline{}, fmt.Errorf("pipeline %q: %w", name, ErrNotFound)
	}
	return p.DeepCopy(), nil
}

// ListRuns returns runs of one pipeline (or all, if pipelineName is ""),
// newest first.
func (s *MemoryStore) ListRuns(pipelineName string) []model.PipelineRun {
	all := slices.Collect(maps.Values(s.runs))
	out := filter(all, func(r model.PipelineRun) bool {
		return pipelineName == "" || r.PipelineName == pipelineName
	})
	for i := range out {
		out[i] = out[i].DeepCopy()
	}
	slices.SortFunc(out, func(a, b model.PipelineRun) int {
		return b.StartedAt.Compare(a.StartedAt) // b before a = newest first
	})
	return out
}

// GetRun returns one run, or an error wrapping ErrNotFound.
func (s *MemoryStore) GetRun(name string) (model.PipelineRun, error) {
	r, ok := s.runs[name]
	if !ok {
		return model.PipelineRun{}, fmt.Errorf("pipelinerun %q: %w", name, ErrNotFound)
	}
	return r.DeepCopy(), nil
}

// CreateRun starts a new run of a pipeline, the way creating a Tekton
// PipelineRun does: the pipeline must exist, every given param must be
// declared by the pipeline, and missing params get their default value.
func (s *MemoryStore) CreateRun(pipelineName string, params map[string]string) (model.PipelineRun, error) {
	p, err := s.GetPipeline(pipelineName)
	if err != nil {
		return model.PipelineRun{}, fmt.Errorf("create run: %w", err)
	}

	for name := range params {
		if !p.HasParam(name) {
			return model.PipelineRun{}, &ValidationError{
				Field:  "params." + name,
				Reason: fmt.Sprintf("pipeline %q has no param named %q", p.Name, name),
			}
		}
	}

	final := make(map[string]string, len(p.Params))
	for _, prm := range p.Params {
		if v, ok := params[prm.Name]; ok {
			final[prm.Name] = v
		} else {
			final[prm.Name] = prm.Default
		}
	}

	s.counter++
	run := model.PipelineRun{
		Name:         fmt.Sprintf("%s-run-%d", p.Name, s.counter),
		PipelineName: p.Name,
		Namespace:    p.Namespace,
		Status:       model.StatusPending,
		Params:       final,
		StartedAt:    s.now(),
	}
	s.runs[run.Name] = run
	return run.DeepCopy(), nil
}

// filter is a generic helper: it works for a slice of any type T.
// (Go 1.18+ generics. The standard library has no Filter for slices yet.)
func filter[T any](items []T, keep func(T) bool) []T {
	var out []T
	for _, item := range items {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}
