# Day 2: Go basics
**Date:** Sun 13 Dec 2026 · **Milestone:** working towards M1

## What I did
- Learned Go basics: variables, types, zero values, constants, functions with multiple returns, arrays vs slices, maps, structs, pointers, `for` / `if` / `switch`
- Learned modules and packages: `go mod init`, `package`, `import`, exported vs unexported names, `internal/`
- Created the `api/` Go module in PipeLens:
  - `internal/model/types.go`: `RunStatus`, `Param`, `Pipeline`, `PipelineRun`
  - `internal/mock/data.go`: fake pipelines and runs
  - `cmd/pipelens-api/main.go`: prints a summary (counts by status, filter, find, average duration)
- Ran `gofmt`, `go vet`, `go run`; branch `day02-go-basics` → PR → merge

## Revision notes
**Why Go:** compiles to one static binary (easy to put in a container), fast builds, simple language, built-in concurrency. Kubernetes, Tekton, Podman, Docker, Prometheus are all written in Go. Alternatives: Rust (faster, harder), Java (heavier runtime), Python (slow, no static types).

**Program shape**
- Every file starts with `package X`. `package main` + `func main()` = runnable program.
- **Module** = a project with a `go.mod` (its name is the import path prefix). **Package** = one folder of `.go` files.
- **Capitalised** names are exported (public): `Pipeline`. Lowercase = private to the package: `countByStatus`.
- `internal/` packages can only be imported by code inside the same module.
- `cmd/<name>/main.go` = where binaries live (standard layout in Kubernetes projects).

**Variables and types**
- `var x int` (zero value) · `x := 5` (declare + infer, only inside functions) · `const`
- **Zero values:** `0`, `""`, `false`, `nil` (slices, maps, pointers), structs = all fields zero. No "undefined".
- Custom type: `type RunStatus string`. Gives type safety for enum-like values.
- Unused variables or imports = compile error.

**Functions:** `func name(a int, b string) (int, error)`. Multiple returns are normal. `_` ignores a value.

**Arrays vs slices**
- Array `[4]int`: fixed size, part of the type, copied on assign. Rarely used directly.
- Slice `[]int`: a view = **pointer to an array + len + cap**. `append` may allocate a new bigger array when cap is full.
- Gotcha: two slices can share the same underlying array, so changing one changes the other until `append` reallocates.
- `var s []T` (nil slice) works fine with `len` and `append`. `make([]T, len, cap)` pre-allocates.

**Maps**
- `m := make(map[string]int)` or literal `map[string]int{"a": 1}`.
- Missing key returns the zero value. Use **comma ok**: `v, ok := m[k]`.
- `delete(m, k)` · iteration order is random · writing to a **nil map panics** (reading is fine).

**Structs:** group fields: `type Pipeline struct { Name string; Tasks []string }`. Create with `Pipeline{Name: "x"}`.

**Pointers:** `&x` = address of x, `*p` = value at p. Go passes everything **by value** (copies), so use a pointer when a function must change the original or the struct is large. No pointer arithmetic.

**Control flow:** only `for` (classic, while-style `for cond {}`, infinite `for {}`, `for i, v := range s`). `if v, ok := f(); ok {}`. `switch` has no fall-through and cases can list several values.

**Tools:** `gofmt -w .` (one standard format, no style debates) · `go vet ./...` (finds suspicious code) · `go run ./cmd/...` · `go build` · `go doc fmt.Printf`.

## Commands
| Command | What it does |
|---|---|
| `go mod init github.com/USER/REPO/api` | create a module |
| `go run ./cmd/pipelens-api` | compile and run |
| `go build -o bin/pipelens-api ./cmd/pipelens-api` | build a binary |
| `gofmt -l .` / `gofmt -w .` | list / fix unformatted files |
| `go vet ./...` | static checks on all packages |
| `go doc time.Duration` | read docs in the terminal |

## Q&A
1. **Difference between a module and a package?**
   A module is the whole project defined by `go.mod`; a package is one folder of Go files inside it.
2. **How does Go decide if a name is public?**
   Capital first letter = exported (visible to other packages); lowercase = private to its package.
3. **What is the zero value of a string, int, bool, slice, map and struct?**
   `""`, `0`, `false`, `nil`, `nil`, and a struct with every field set to its zero value.
4. **What is a slice made of?**
   A pointer to an underlying array, a length and a capacity.
5. **Why can changing one slice change another?**
   Both can point at the same underlying array. They stay linked until `append` needs more capacity and copies to a new array.
6. **What happens if you read a missing key from a map? Write to a nil map?**
   Reading gives the zero value (use `v, ok := m[k]` to check). Writing to a nil map panics, so create it with `make` first.
7. **Go passes arguments by value. What does that mean, and when do you use a pointer?**
   The function gets a copy. Use a pointer when the function must change the caller's value, or to avoid copying a large struct.
8. **Why did we make `RunStatus` its own type instead of using `string`?**
   Type safety: the compiler won't let a random string be used where a status is expected, and the constants document the allowed values.
9. **What does `:=` do, and where can't you use it?**
   Declares and assigns with the type inferred. It only works inside functions, not at package level.
10. **Why does `mock.PipelineRuns` take `now` as a parameter?**
    So the output is predictable and testable, instead of depending on the real clock.
