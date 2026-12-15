// Package model holds the core data types of PipeLens.
// They are a simplified copy of Tekton's own Pipeline and PipelineRun types.
package model

import "time"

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
