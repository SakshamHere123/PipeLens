# PipeLens

A control centre for [Tekton](https://tekton.dev) pipelines: list, start and watch
PipelineRuns with live logs, and schedule pipelines with a custom Kubernetes resource.

**Stack:** Go · Kubernetes (client-go, controller-runtime) · Tekton · React + TypeScript + PatternFly · Podman

> 🚧 Work in progress. Built as a learning project ahead of my internship with the
> OpenShift Pipelines team at Red Hat.

## Repository layout
| Folder | What it holds |
|---|---|
| `api/` | Go REST API |
| `controller/` | Go Kubernetes controller (`PipelineSchedule` CRD) |
| `ui/` | React frontend |
| `tasks/` | Custom Tekton Tasks |
| `.tekton/` | CI pipelines for this repo |
| `deploy/` | Kubernetes manifests (Kustomize) |
| `notes/` | Daily learning notes |

## Roadmap
- [ ] M1 Go API · [ ] M2 Container image · [ ] M3 Runs on Kubernetes
- [ ] M4 Tekton CI · [ ] M5 Tekton integration · [ ] M6 React UI
- [ ] M7 Scheduler controller · [ ] M8 Docs and demo