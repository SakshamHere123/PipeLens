// Package model holds the core data types of PipeLens.
// They are a simplified copy of Tekton's own Pipeline and PipelineRun types.
package model

import (
	"maps"
	"slices"
	"time"
)

// RunStatus is the state of a PipelineRun.
type RunStatus string

const (
	StatusPending   RunStatus = "Pending"
	StatusRunning   RunStatus = "Running"
	StatusSucceeded RunStatus = "Succeeded"
	StatusFailed    RunStatus = "Failed"
)

// Param is one input to a Pipeline, e.g. the git URL to clone.
type Param struct {
	Name    string
	Default string
}

// Pipeline is a reusable definition: an ordered list of tasks plus inputs.
type Pipeline struct {
	Name      string
	Namespace string
	Tasks     []string
	Params    []Param
	Labels    map[string]string
}

// PipelineRun is one execution of a Pipeline.
type PipelineRun struct {
	Name         string
	PipelineName string
	Namespace    string
	Status       RunStatus
	Params       map[string]string // param name -> value used for this run
	StartedAt    time.Time
	Duration     time.Duration // 0s while still running
}

// IsFinished reports whether the run has stopped (successfully or not).
// Value receiver: it only reads the run, so a copy is fine.
func (r PipelineRun) IsFinished() bool {
	return r.Status == StatusSucceeded || r.Status == StatusFailed
}

// DeepCopy returns a copy that shares no memory with the original.
// A plain assignment (r2 := r) copies the struct, but the Params map is
// still shared. Kubernetes generates DeepCopy() for every API type for this reason.
func (r PipelineRun) DeepCopy() PipelineRun {
	out := r
	out.Params = maps.Clone(r.Params)
	return out
}

// DeepCopy returns a copy of the pipeline that shares no slices or maps.
func (p Pipeline) DeepCopy() Pipeline {
	out := p
	out.Tasks = slices.Clone(p.Tasks)
	out.Params = slices.Clone(p.Params)
	out.Labels = maps.Clone(p.Labels)
	return out
}

// HasParam reports whether the pipeline declares a param with this name.
func (p Pipeline) HasParam(name string) bool {
	for _, prm := range p.Params {
		if prm.Name == name {
			return true
		}
	}
	return false
}
