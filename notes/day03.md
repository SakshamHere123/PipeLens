# Day 3: Methods, interfaces, errors, generics, testing
**Date:** Wed 16 Dec 2026 · **Milestone:** working towards M1

## What I did
- Merged the Day 2 PR (`day02-go-basics`) into `main`
- Added methods to the model: `PipelineRun.IsFinished()`, `PipelineRun.DeepCopy()`, `Pipeline.DeepCopy()`, `Pipeline.HasParam()`
- Created `internal/store`:
  - `store.go`: the `Store` interface, sentinel error `ErrNotFound`, custom error type `ValidationError`
  - `memory.go`: `MemoryStore` (maps + injected clock), `NewMemoryStore` constructor, generic `filter[T]`
  - `CreateRun` works like Tekton: pipeline must exist, undeclared params are rejected, missing params get defaults
- Wrote table-driven tests: `memory_test.go`, `types_test.go` (store coverage ~96%)
- Rewrote `main.go` to use the `Store` interface
- Branch `day03-store-tests` → PR → merge

## Revision notes
**Methods**
- A method is a function with a **receiver**: `func (r PipelineRun) IsFinished() bool`.
- **Value receiver** `(r T)`: works on a copy; use for small, read-only methods.
- **Pointer receiver** `(s *T)`: can modify the original and avoids copying; use when the method changes state or the struct is big. Rule of thumb: if one method needs a pointer, make them all pointers.
- Constructors are just functions named `NewX` that return a ready value (usually `*X`).

**Interfaces**
- An interface is a **set of method signatures**: `type Store interface { GetRun(string) (PipelineRun, error); ... }`.
- **Satisfied implicitly:** any type with those methods is a `Store`. No `implements` keyword.
- Why: code depends on *behaviour*, not a concrete type, so we can swap `MemoryStore` for a Tekton-backed store later, or a fake in tests.
- Go proverb: **"accept interfaces, return structs"**. `printSummary(s store.Store)` accepts an interface; `NewMemoryStore` returns `*MemoryStore`.
- Keep interfaces small (`io.Reader` has 1 method). `error` itself is an interface: `Error() string`.
- Compile-time check: `var _ Store = (*MemoryStore)(nil)`.
- `any` = `interface{}` = any value at all.

**Errors**
- Errors are ordinary **values** returned last: `v, err := f(); if err != nil { return ..., err }`. No exceptions.
- `errors.New("not found")`: a **sentinel** error (fixed value) callers can compare against.
- `fmt.Errorf("create run: %w", err)`: **wrap** with context. The chain keeps the original.
- `errors.Is(err, ErrNotFound)`: is this error (or anything it wraps) that value?
- `errors.As(err, &vErr)`: is there an error of this *type* in the chain? If yes, fill `vErr` with it.
- Custom error type = a struct with an `Error() string` method (here on a pointer: `*ValidationError`).
- Kubernetes does the same thing: `apierrors.IsNotFound(err)`.
- `panic` is only for impossible situations (programmer bugs), not normal errors.

**DeepCopy (very Kubernetes!)**
- `b := a` copies a struct, but its maps and slices are **still shared** (they're pointer-like inside).
- So a store returning a struct could be modified through its map field. Fix: `maps.Clone`, `slices.Clone` in a `DeepCopy()` method.
- Kubernetes *generates* `DeepCopy()` for every API type, and you must DeepCopy objects you get from an informer cache before changing them.

**Generics (Go 1.18+)**
- `func filter[T any](items []T, keep func(T) bool) []T` works for any element type.
- `T any` = type parameter with constraint `any`. Other constraints: `comparable`, `cmp.Ordered`.
- Use generics for data-structure helpers; don't over-use them.

**Testing**
- File `x_test.go`, function `func TestXxx(t *testing.T)`, run `go test ./...`.
- `t.Errorf` = report and continue · `t.Fatalf` = report and stop this test · `t.Helper()` = report the caller's line.
- **Table-driven tests**: a slice of cases + a loop + `t.Run(tc.name, ...)` per case. Standard in Kubernetes/Tekton.
- Inject dependencies (clock via `now func() time.Time`) so tests are deterministic.
- Fresh state per test case so cases don't affect each other.

**Standard library used:** `slices.SortFunc`, `slices.Clone`, `slices.Collect`, `maps.Clone`, `maps.Values`, `strings.Compare`, `time.Time.Compare`.

## Commands
| Command | What it does |
|---|---|
| `go test ./...` | run all tests |
| `go test ./... -v` | verbose: every test and subtest |
| `go test ./internal/store -run TestCreateRun` | run tests whose names match a regex |
| `go test ./... -cover` | show % of code covered |
| `go test ./internal/store -coverprofile=cover.out && go tool cover -html=cover.out -o cover.html` | coverage report you can open in a browser |
| `go test -count=1 ./...` | don't use cached results |

## Q&A
1. **Value vs pointer receiver: when do you use each?**
   Pointer when the method modifies the receiver or the struct is large; value for small read-only methods. Be consistent within a type.
2. **How does a type "implement" an interface in Go?**
   Just by having all the interface's methods. It's implicit; there's no `implements` keyword.
3. **Why does PipeLens code use `store.Store` instead of `*MemoryStore`?**
   So the implementation can be swapped (Tekton-backed store, test fake) without changing callers.
4. **What does `var _ Store = (*MemoryStore)(nil)` do?**
   A compile-time check that `*MemoryStore` satisfies `Store`. It costs nothing at runtime.
5. **Difference between `errors.Is` and `errors.As`?**
   `Is` checks for a specific error *value* (like `ErrNotFound`) anywhere in the chain. `As` looks for an error of a specific *type* and gives you that value so you can read its fields.
6. **What does `%w` do in `fmt.Errorf`?**
   Wraps the original error: the message gets context, and `errors.Is/As` can still find the original.
7. **Why do we need `DeepCopy()`?**
   Copying a struct copies only the top level. Maps and slices inside are shared, so changes through a "copy" can alter the original. DeepCopy clones them too.
8. **What is a table-driven test, and why use it?**
   A list of test cases (inputs + expected outputs) run in a loop with `t.Run`. Adding a case is one line, failures show which case broke, and it's the style used across Kubernetes and Tekton.
9. **`t.Errorf` vs `t.Fatalf`?**
   `Errorf` records a failure and keeps going; `Fatalf` records it and stops the current test (use when continuing makes no sense, e.g. a nil result).
10. **Why inject the clock (`now func() time.Time`)?**
    So tests control time and always get the same result.
11. **What does `filter[T any]` mean?**
    A generic function: `T` is a type parameter, so it works on slices of any type.
