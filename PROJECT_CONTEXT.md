# PROJECT_CONTEXT.md

> **What this file is for:** the single place where the state of this project and learning plan is recorded.
> If a chat runs out of context, upload this file to a new chat and say "resume from PROJECT_CONTEXT.md".
> **Rule:** something counts as done only when it is ticked here or exists in the repo. Nothing is assumed to be done.

---

## 0. Quick resume card (read this first)

| Field | Value |
|---|---|
| Learner | Saksham Shrivastava, incoming intern at Red Hat, **OpenShift Pipelines team** |
| Plan window | **Sat 12 Dec 2026 to Mon 4 Jan 2027** (24 days, 4 weeks) |
| Current status | Day 1 ✅. Day 2 code pushed on branch `day02-go-basics` (verified 16 Dec) but **PR not merged yet**. Day 3 lesson + code delivered; **not yet pushed by learner.** |
| Current day | **Day 3 (in progress): methods, interfaces, errors, generics, testing.** Next: Day 4 (concurrency) |
| Project | **PipeLens**: a Tekton pipeline dashboard and scheduler (Go + React + Kubernetes + Tekton) |
| Repo | https://github.com/SakshamHere123/PipeLens (public). Verified 12 Dec: skeleton + README + .gitignore + notes/day01.md on `main` (commit f27de91, signed off). PROJECT_CONTEXT.md was **not** in the repo yet |
| GitHub user | SakshamHere123 |
| Machine | Windows 11 + **Fedora 45 on WSL2** (kernel 6.18 WSL2), 16 GB RAM. Use **dnf** commands |
| Level | Treat as **complete beginner** in Go, Kubernetes, Docker, JS, React (some prior JS/React/Docker exposure) |
| Last updated | 16 Dec 2026 |

---

## 1. Goal

1. Learn everything the manager listed, from the basics up to the level used on the job:
   - Kubernetes and container basics
   - Go (go.dev)
   - React and JavaScript for the frontend
   - Tekton (tekton.dev)
2. Learn it by building one industry-style project that looks like the team's real work.
3. Get started in open source (Red Hat is upstream-first), with the aim of a first upstream contribution by the end.
4. Keep notes and this file up to date so the learning can be resumed and reviewed later.

### Why these four skills (what the team actually does)
- **Red Hat OpenShift Pipelines** is Red Hat's supported product built on the upstream **Tekton** project. It ships as an Operator and bundles Tekton Pipelines, Triggers, the `tkn` CLI, Chains, Results, **Pipelines-as-Code** and other parts. The latest release line in the docs is 1.24, and upstream Tekton Pipelines is on the v1.x LTS line (v1.15 LTS was released in Aug 2026).
- Tekton, its controllers, `tkn` and the Operator are written in **Go** and run on **Kubernetes**, so Go and Kubernetes are the core skills.
- The Pipelines pages in the OpenShift web console come from a separate **React dynamic plugin** (`openshift-pipelines/console-plugin`, written in TypeScript with the PatternFly design system). That is where **React/JS** comes in.
- **Upstream to downstream:** the team works upstream in `github.com/tektoncd/*`, and those changes are then packaged into the product (`github.com/openshift-pipelines/*`). This is how Red Hat works across all its products.

---

## 2. The project: PipeLens

**One line:** a small "control centre" for Tekton. A Go API and a React (PatternFly) UI let you list, start and watch Tekton Pipelines and PipelineRuns with live logs. A Go Kubernetes controller adds a `PipelineSchedule` custom resource that runs pipelines on a cron schedule. PipeLens is built, tested and deployed by its own Tekton pipeline.

**Why this project:** it mirrors the team's real codebase almost one to one:

| PipeLens part | What it mirrors at Red Hat |
|---|---|
| `api/`: Go REST API using `client-go` and the Tekton clientset | `tkn` CLI, Tekton Results API, backend services |
| `ui/`: React + TypeScript + PatternFly | OpenShift Pipelines console plugin, Tekton Dashboard |
| `controller/`: Go controller with a `PipelineSchedule` CRD | Tekton controllers, the OpenShift Pipelines Operator |
| `.tekton/`: CI pipeline for the repo itself | Pipelines-as-Code, the team's own CI |
| `tasks/`: a custom Tekton Task or StepAction | Tekton Catalog and Hub tasks |
| `deploy/`: Kustomize manifests | How operators and products ship manifests |

### Target architecture
```
                ┌──────────────── kind cluster (local Kubernetes) ─────────────────┐
 Browser ──►  pipelens-ui (React/PatternFly, nginx)                                 │
                  │  REST + SSE (live logs)                                        │
                  ▼                                                                │
              pipelens-api (Go) ──client-go / tekton clientset──► kube-apiserver   │
                                                                     ▲   │         │
              pipelens-controller (Go) ── watches PipelineSchedule ──┘   ▼         │
                                         creates PipelineRuns ──► Tekton controller│
                                                                   └─► Pods run Steps
 GitHub push ──► Tekton Triggers / EventListener ──► CI pipeline builds PipeLens    │
                └──────────────────────────────────────────────────────────────────┘
```

### Planned repo layout
```
pipelens/
├── api/            # Go REST API (cmd/, internal/, go.mod)
├── controller/     # Go controller (kubebuilder): PipelineSchedule CRD
├── ui/             # React + TS + Vite + PatternFly
├── tasks/          # custom Tekton Task/StepAction
├── .tekton/        # CI pipeline definitions for this repo
├── deploy/         # Kustomize base + overlays
├── docs/           # architecture notes and diagrams
├── notes/          # Saksham's learning notes, one file per day
├── Makefile
├── README.md
└── PROJECT_CONTEXT.md
```

### Milestones
- [x] **M0**: tools installed, repo created, notes folder started (12 Dec, commit f27de91)
- [ ] **M1**: Go API with mock data, plus tests
- [ ] **M2**: API containerised (Containerfile, UBI base image), image pushed to Quay.io
- [ ] **M3**: API runs on kind and reads real Kubernetes objects through client-go
- [ ] **M4**: Tekton installed; CI pipeline (clone → test → build → deploy) runs for PipeLens
- [ ] **M5**: API lists, starts and streams logs of PipelineRuns through the Tekton clientset
- [ ] **M6**: React UI shows Pipelines and Runs, a "Start" button and live logs
- [ ] **M7**: `PipelineSchedule` controller works (stretch goal)
- [ ] **M8**: README, architecture diagram, demo; first upstream issue chosen or PR opened

---

## 3. How each day works

Each day has four parts. If you have more time on a given day, do two days in a row.

1. **Theory** (~40%): what the thing is, **why** we use it, **how it works inside**, **alternatives**, and **what Red Hat uses**.
2. **Hands-on** (~20%): small exercises in isolation.
3. **Project** (~40%): apply it to PipeLens.
4. **Notes and checkpoint**: write `notes/dayNN.md` (summary, commands, gotchas, 3 interview-style questions), then update this file.

Legend: ⭐ = core (don't skip) · 🧪 = stretch (do it if time allows)

---

## 4. Plan: week by week, day by day

### WEEK 1 (Sat 12 Dec to Fri 18 Dec): Foundations, Go and Containers
**Week goal:** write idiomatic Go, understand what a container really is, ship the first image (M0 to M2).

| Day | Date | Topic | Theory | Project task |
|---|---|---|---|---|
| 1 ⭐ | Sat 12 Dec | **Setup and the Red Hat landscape** | Open source and upstream-first; RHEL/Fedora/CentOS Stream; OpenShift = enterprise Kubernetes; OpenShift Pipelines = downstream Tekton; Operators; CNCF/CDF. Git workflow refresher (branch, rebase, signed-off commits / DCO). | Install Go, Node LTS, Git, VS Code (Go + ESLint extensions), Podman (or Docker), kind, kubectl, tkn. Create the `pipelens` repo, README, `notes/`. **M0** |
| 2 ⭐ | Sun 13 Dec | **Go 1: language basics** | Why Go (static binaries, fast builds, concurrency, the language of Kubernetes). Types, zero values, `:=`, functions with multiple returns, slices vs arrays (how a slice works inside), maps, structs, pointers, `for`/`switch`. Modules (`go mod`), packages, `gofmt`, `go vet`. Alternatives: Rust, Java, Python and why cloud-native chose Go. | Go Tour exercises; `api/` module; `Pipeline` and `PipelineRun` structs with mock data |
| 3 ⭐ | Mon 14 Dec | **Go 2: methods, interfaces, errors, testing** | Methods and receivers (value vs pointer); interfaces are satisfied implicitly (key to Kubernetes code); embedding; errors as values, `errors.Is/As`, wrapping with `%w`; generics basics; `go test`, table-driven tests, coverage. | A `Store` interface with an in-memory implementation; table-driven tests |
| 4 ⭐ | Tue 15 Dec | **Go 3: concurrency** | Goroutines and the Go scheduler, channels (buffered vs unbuffered), `select`, `sync.WaitGroup/Mutex`, **`context.Context`** (cancellation and timeouts, used everywhere in Kubernetes), worker pools, race detector (`-race`). | Background "run simulator" that updates mock run statuses through goroutines and channels |
| 5 ⭐ | Wed 16 Dec | **Go 4: HTTP APIs** | `net/http`, the router in Go 1.22+ (`GET /path/{id}`), JSON encode/decode, middleware (logging, CORS), structured logging with `log/slog`, config through env vars and flags, project layout (`cmd/`, `internal/`). Alternatives: Gin, Echo, chi. | REST endpoints: `GET /api/pipelines`, `GET /api/runs`, `POST /api/runs`; handler tests with `httptest`. **M1** |
| 6 ⭐ | Thu 17 Dec | **Containers 1: theory** | Container vs VM; Linux **namespaces**, **cgroups**, union filesystems / image layers; OCI image and runtime specs; runtimes (runc, crun, containerd, **CRI-O**, the runtime OpenShift uses). **Podman** (daemonless, rootless, Red Hat's tool) vs Docker; Buildah, Skopeo; **UBI** base images. | Run containers by hand; inspect layers; `podman run --rm -it` exercises |
| 7 ⭐ | Fri 18 Dec | **Containers 2: build and ship** | `Containerfile`/Dockerfile, multi-stage builds, caching, small and secure images (distroless / ubi-micro, non-root user), ports, volumes, networks, env vars, compose. Registries: Quay.io, Docker Hub, GHCR; tags vs digests. | Multi-stage Containerfile for `api` (UBI); push to Quay.io. **M2**. Week-1 review and notes |

### WEEK 2 (Sat 19 Dec to Fri 25 Dec): Kubernetes, from user to developer
**Week goal:** deploy and debug apps on Kubernetes, then write Go code that talks to the Kubernetes API (M3).

| Day | Date | Topic | Theory | Project task |
|---|---|---|---|---|
| 8 ⭐ | Sat 19 Dec | **Kubernetes architecture** | Why orchestration; control plane (kube-apiserver, etcd, scheduler, controller-manager), nodes (kubelet, kube-proxy, container runtime); **declarative desired state plus reconciliation loops** (the most important idea); what happens on `kubectl apply`. Alternatives: Nomad, Docker Swarm, ECS. Distributions: OpenShift, EKS, GKE, AKS, k3s; local options: kind, minikube, OpenShift Local (CRC). | Create a kind cluster; kubectl basics (`get/describe/logs/exec/explain`) |
| 9 ⭐ | Sun 20 Dec | **Workloads and networking** | Pods (multi-container pods, init containers, sidecars), ReplicaSets, Deployments (rolling updates, rollback), labels and selectors, Services (ClusterIP/NodePort/LoadBalancer), DNS, Ingress vs **OpenShift Routes**, Jobs and CronJobs, DaemonSets, StatefulSets. | Deploy `api` with a Deployment and a Service; port-forward and call it |
| 10 ⭐ | Mon 21 Dec | **Config, storage and health** | ConfigMaps, Secrets (and why base64 is not encryption), env vs mounted files, liveness/readiness/startup probes, requests and limits, QoS, namespaces, PV/PVC/StorageClass (Tekton workspaces use these). Kustomize vs Helm. | Add probes, resources and a ConfigMap to `api`; set up the `deploy/` Kustomize base |
| 11 ⭐ | Tue 22 Dec | **The Kubernetes API and security** | The API: groups, versions, kinds (GVK), resources, `spec` vs `status`, `metadata` (ownerReferences, finalizers, labels, annotations); **CRDs**; watch/list; `kubectl -v=8` to see raw HTTP calls. RBAC: ServiceAccount, Role/ClusterRole, bindings. **OpenShift additions:** Projects, Routes, SCCs (stricter security), `oc` CLI, OperatorHub/OLM. | Write RBAC so the `api` ServiceAccount can read Pods; look at API calls with `-v=8` |
| 12 ⭐ | Wed 23 Dec | **Go + Kubernetes: client-go** | client-go: typed clientset, dynamic client, in-cluster vs kubeconfig config; **informers, listers, work queues** (how every controller is built); `apimachinery` types. | `api` lists real Pods/Deployments from the cluster; runs in-cluster with RBAC. **M3** |
| 13 ⭐ | Thu 24 Dec | **Controllers and Operators** | The reconcile pattern in depth (level-triggered, idempotent); controller-runtime and **kubebuilder**; **knative.dev/pkg** (the framework Tekton itself uses); the Operator pattern and the Operator SDK (Red Hat); OLM. | 🧪 Scaffold `controller/` with kubebuilder; define a `PipelineSchedule` CRD (spec: cron, pipelineRef, params) |
| 14 | Fri 25 Dec | **Buffer and revision (Christmas 🎄)** | Week-2 recap; mini-quiz; troubleshooting drill (CrashLoopBackOff, ImagePullBackOff, Pending pods). | Catch up on anything unfinished; tidy notes |

### WEEK 3 (Sat 26 Dec to Thu 1 Jan): Tekton (the team's product), then JavaScript
**Week goal:** know Tekton deeply, from YAML to internals, and run PipeLens CI on Tekton (M4, M5).

| Day | Date | Topic | Theory | Project task |
|---|---|---|---|---|
| 15 ⭐ | Sat 26 Dec | **CI/CD and Tekton basics** | CI vs CD vs continuous deployment; pipelines as code. Tekton building blocks: **Step, Task, Pipeline, TaskRun, PipelineRun**, params, results, **workspaces**, `runAfter`, `when` expressions, `finally`. Why Tekton: Kubernetes-native, declarative, vendor-neutral (CD Foundation). Alternatives: Jenkins, GitHub Actions, GitLab CI, Argo Workflows, Drone. | Install Tekton Pipelines on kind and the `tkn` CLI; hello-world Task, then a Pipeline |
| 16 ⭐ | Sun 27 Dec | **Real pipelines** | Reusable tasks: Tekton Hub / Artifact Hub, catalogs; **resolvers** (git, hub, bundles, cluster); StepActions; image building inside a cluster (**Buildah**, Kaniko) and why it's tricky (privileges); secrets for registry and git auth. | `.tekton/ci.yaml`: git-clone → `go test` → buildah build/push → deploy to kind. **M4** |
| 17 ⭐ | Mon 28 Dec | **Events and GitOps** | **Tekton Triggers**: EventListener, TriggerBinding, TriggerTemplate, Interceptors; **Pipelines-as-Code** (Red Hat-led: `.tekton/` folder in the repo, PR status checks); GitOps and Argo CD (**OpenShift GitOps**), and how CI (Tekton) and CD (Argo CD) work together. | Trigger the CI pipeline from a webhook (smee.io or a local curl event); write a custom Task in `tasks/` |
| 18 ⭐ | Tue 29 Dec | **Tekton internals and supply chain** | How a TaskRun becomes a Pod; the **entrypoint** binary and step ordering; the reconciler code in `tektoncd/pipeline` (knative-based); status conditions; **Tekton Chains** (signing, provenance, SLSA, Sigstore/cosign); **Tekton Results** (long-term history); pruning; Manual Approval Gate. | `api` uses the Tekton Go clientset: list Pipelines/PipelineRuns, create a PipelineRun, stream TaskRun pod logs over SSE. **M5** |
| 19 ⭐ | Wed 30 Dec | **Modern JavaScript and TypeScript** | How JS runs (event loop, call stack, microtasks); ES6+: let/const, arrow functions, destructuring, spread, modules, classes; Promises and `async/await`; `fetch`; npm/package.json; **TypeScript** basics (types, interfaces, generics, why the console is written in TS). | Small TS scripts that call the PipeLens API |
| 20 ⭐ | Thu 31 Dec | **React 1** | Why React (declarative UI, virtual DOM, reconciliation; note the parallel with Kubernetes!); Vite; JSX, components, props, state, `useState`, `useEffect`, lists and keys, conditional rendering, forms. Alternatives: Angular, Vue, Svelte. | Scaffold `ui/` (Vite + React + TS); Pipelines list page fetching from the API |

### WEEK 4 (Fri 1 Jan to Mon 4 Jan): React, integration, open source, polish
**Week goal:** a working end-to-end PipeLens, first steps into upstream Tekton, ready for day one (M6 to M8).

| Day | Date | Topic | Theory | Project task |
|---|---|---|---|---|
| 21 ⭐ | Fri 1 Jan | **React 2 and PatternFly** | Custom hooks, Context, React Router, data fetching and polling (and when to use TanStack Query), `EventSource` for live logs, error and loading states; **PatternFly** (Red Hat's open source design system used by OpenShift); OpenShift **console dynamic plugins** (how the real Pipelines UI is shipped); testing with Vitest + React Testing Library. | Runs page with status labels, a "Start pipeline" modal (params form), live log viewer. **M6** |
| 22 ⭐ | Sat 2 Jan | **Integration and deployment** | Serving a SPA through nginx, CORS vs reverse proxy, Kustomize overlays (dev/prod), how everything fits together end to end. | Containerise `ui`; deploy api + ui on kind; PipeLens CI pipeline builds both images. 🧪 Finish the `PipelineSchedule` reconciler (creates PipelineRuns on schedule). **M7** |
| 23 ⭐ | Sun 3 Jan | **Open source the Red Hat way** | Red Hat open source participation guidelines; the `tektoncd` community (repos, TEPs, working groups, Slack, community meetings, CONTRIBUTING, DCO sign-off, OWNERS / Prow `/lgtm` `/approve`); fork → branch → PR → review → rebase/squash; writing good issues and commit messages. | Clone `tektoncd/pipeline` (or `tektoncd/cli` / `tektoncd/dashboard`), build it and run unit tests; find 2 to 3 `good first issue`s; comment on one or open a docs/test PR |
| 24 ⭐ | Mon 4 Jan | **Polish and readiness** | Full recap; interview-style self-check; how to try the real product: OpenShift Local (CRC) or the Red Hat Developer Sandbox with the OpenShift Pipelines Operator and console. | README, architecture diagram, short demo recording; final notes; first-week internship checklist. **M8** |

### Stretch backlog (after 4 Jan or whenever there's spare time)
- 🧪 Install the OpenShift Pipelines Operator on OpenShift Local or the Developer Sandbox and compare it with upstream Tekton
- 🧪 Rebuild the PipeLens UI as an **OpenShift console dynamic plugin**
- 🧪 Sign PipeLens images with Tekton Chains and verify them with cosign
- 🧪 e2e tests for the controller with envtest
- 🧪 Prometheus metrics endpoint in `api`

---

## 5. Constraints and decisions

| # | Decision | Reason |
|---|---|---|
| D1 | Local cluster = **kind** (with minikube as backup) | Lightweight, the tool Tekton upstream uses for its own e2e tests |
| D2 | Container tool = **Podman** (Docker is fine if already installed) | Red Hat's tool; same commands as Docker |
| D3 | Base images = **UBI** (Red Hat Universal Base Image) | What Red Hat products ship on |
| D4 | Registry = **Quay.io** | Red Hat's registry, free public repos |
| D5 | Frontend = **React + TypeScript + Vite + PatternFly** | Matches the OpenShift console plugin stack |
| D6 | Tekton API version = **tekton.dev/v1** | v1beta1 is old; write v1 everywhere |
| D7 | Go: latest stable; stdlib `net/http` router (no framework) | Learn fundamentals first; Kubernetes projects keep dependencies minimal |
| D8 | One-file resume: this document | The learner's request |

| D9 | Dev environment = **Fedora 45 on WSL2**; all commands given for Fedora (`dnf`) | Containers are a Linux kernel feature; Red Hat engineers work on Linux |
| D10 | Workflow = feature branch per day (`dayNN-topic`) → PR → merge into `main`; commits signed off with `git commit -s` | Practise the upstream PR workflow from day one (Tekton's exact CLA/DCO rules to be checked on Day 23) |
| D11 | `tkn` CLI install moved from Day 1 to Day 15; kind *cluster creation* stays on Day 8 | Keep Day 1 light; install tools when they're first used |
| D12 | From Day 2 on, Claude writes `notes/dayNN.md` for each day: **what I did + short revision notes + Q&A** | Learner's request, for quick revision later |
| D13 | Go module path = `github.com/SakshamHere123/PipeLens/api` (module lives in `api/`) | Each component (api, controller) gets its own module, like many Kubernetes repos |

**Open questions:**
- [x] OS/RAM: Windows 11 + Linux, 16 GB (answered 11 Dec)
- [x] Level: beginner everywhere, start from basics (answered 11 Dec)
- [x] GitHub: SakshamHere123, public repo PipeLens (answered 11 Dec)
- [x] Environment: Fedora 45 on WSL2 (answered 12 Dec)

---

## 6. Progress log

| Date | Day(s) covered | What was done | Notes / blockers |
|---|---|---|---|
| 11 Dec 2026 | Day 0 | Plan and PROJECT_CONTEXT.md created | Nothing built yet |
| 11 Dec 2026 | Day 1 (lesson) | Day 1 lesson given: upstream/downstream model, Red Hat stack map, Git internals and PR workflow, DCO; install steps for Git, Go, Node (nvm), Podman, kubectl, kind, VS Code; repo skeleton + first PR | — |
| 12 Dec 2026 | Day 1 ✅ | Learner installed everything on Fedora 45/WSL2 (Git 2.56, Go 1.27.5, Node 26, npm 11, Podman 6.2, kubectl 1.37, kind 0.33, VS Code). Skeleton merged to main | Checkpoint answers not sent; model answers in notes/day01.md |
| 12 Dec 2026 | Day 2 (lesson) | Go basics lesson; `api/` module code written and tested by Claude (go vet clean, runs); notes/day02.md | Learner pushed branch `day02-go-basics` (def19bb): api code + own notes/day01.md answers. PR not merged; notes/day02.md + PROJECT_CONTEXT.md not committed |
| 16 Dec 2026 | Day 3 (lesson) | Methods/interfaces/errors/generics/testing lesson. Code written + tested by Claude: model methods, `internal/store` (Store interface, MemoryStore, ErrNotFound, ValidationError, generic filter), table-driven tests (store ~96% coverage), main.go uses Store. notes/day03.md | Waiting for learner to merge Day 2 PR and push `day03-store-tests` |

## 7. Completed tasks
- [x] Learning plan created (11 Dec)
- [x] GitHub repo created by learner (11 Dec)
- [x] Day 1: tools installed, skeleton merged (M0) (12 Dec)
- [x] Day 2: api module pushed on branch (16 Dec, PR still open)

## 8. Pending tasks / next steps
1. Merge the Day 2 PR (`day02-go-basics`) into `main`
2. **Finish Day 3** on branch `day03-store-tests`: add the store package, model methods, tests, new main.go, notes/day02.md, notes/day03.md, PROJECT_CONTEXT.md → `go test ./...` green → PR → merge
3. Then **Day 4: concurrency** → make MemoryStore safe with `sync.RWMutex`, add a goroutine "run simulator" that moves runs Pending → Running → Succeeded/Failed, use `context.Context` to stop it, test with `-race`

### Current code in `api/` (after Day 3, as written by Claude; verify against repo)
```
api/
├── go.mod                         # module github.com/SakshamHere123/PipeLens/api (go 1.27.5 in learner's repo)
├── cmd/pipelens-api/main.go       # builds MemoryStore, printSummary(store.Store), demos CreateRun + errors.Is/As
└── internal/
    ├── model/types.go             # RunStatus consts; Param, Pipeline, PipelineRun; IsFinished, DeepCopy, HasParam
    ├── model/types_test.go        # TestIsFinished, TestPipelineRunDeepCopy
    ├── mock/data.go               # Pipelines(), PipelineRuns(now)
    ├── store/store.go             # Store interface, ErrNotFound, *ValidationError
    ├── store/memory.go            # MemoryStore (maps, now func, counter), NewMemoryStore, filter[T]
    └── store/memory_test.go       # table-driven tests: List/Get pipelines, ListRuns, CreateRun, unique names, copy safety, filter
```
Run names from CreateRun: `<pipeline>-run-<counter>`. MemoryStore is **not goroutine-safe yet** (Day 4).

## 9. Key resources
- Go: go.dev/tour · go.dev/doc/effective_go · gobyexample.com
- Containers: Podman docs (podman.io) · Red Hat "What is a container" articles
- Kubernetes: kubernetes.io/docs (Concepts and Tasks) · kind.sigs.k8s.io · client-go examples · kubebuilder book (book.kubebuilder.io)
- Tekton: tekton.dev/docs · github.com/tektoncd/pipeline (docs/ and examples/) · Tekton Hub / Artifact Hub · pipelinesascode.com
- Red Hat product: docs.redhat.com → Red Hat OpenShift Pipelines · github.com/openshift-pipelines
- Frontend: react.dev · typescriptlang.org/docs · patternfly.org · github.com/openshift-pipelines/console-plugin · github.com/tektoncd/dashboard
- Open source: Red Hat Open Source Participation Guidelines · Tekton CONTRIBUTING.md and community repo
