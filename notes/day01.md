# Day 1: Setup, Red Hat landscape, Git
## Key ideas (in my own words)
## Commands I learned
## Gotchas / errors I hit and how I fixed them
## Checkpoint answers
## Questions to ask

1. **Upstream vs. Downstream (OpenShift Pipelines example)**
* **Upstream:** The open-source community project where new features are built first — **Tekton** (and Kubernetes).
* **Downstream:** The enterprise-hardened, security-patched, and commercially supported product packaged from upstream — **Red Hat OpenShift Pipelines**.


2. **Why Red Hat pushes upstream first (instead of keeping a private fork)**
* **No fork drift:** Maintaining a separate fork means endlessly resolving painful merge conflicts every time upstream releases a new version.
* **Shared maintenance:** Code accepted upstream gets reviewed, tested, and maintained by the whole community, and flows cleanly into future downstream releases.


3. **What a Git branch is (in terms of commits)**
* A lightweight, movable **pointer to a single commit** (the latest commit on that line of work).
* Every commit points back to its parent commit; creating a branch just creates a new pointer, and making a new commit moves that pointer forward.


4. **When to rebase vs. merge (and why upstream prefers rebase)**
* **When to rebase:** When bringing the latest `main` changes into your own local feature branch before opening or merging a PR. *(Rule: never rebase a shared branch that others are actively working on.)*
* **Why upstream prefers it:** It produces a **clean, linear commit history** without noisy `"Merge branch 'main' into..."` commits, making `git log`, code reviews, and `git bisect` much easier to follow.


5. **Why containers need Linux, and how WSL2 solves it on Windows**
* Containers are not virtual machines—they rely directly on **Linux kernel features**: **namespaces** (process/network isolation) and **cgroups** (CPU/memory limits).
* **WSL2** runs a real Linux kernel inside a lightweight VM on Windows, giving container tools (Podman, kind, Kubernetes, Tekton) the native kernel environment they require.