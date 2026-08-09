# AGENTS.md

## What this is

`go-bench-runner` is a Go library (module `github.com/sirkon/go-bench-runner`) that
starts Go benchmarks in a subprocess and collects their results. It is **early-stage
work in progress**: the current code does **not compile** (two `missing return`
errors in `internal/benchmark`), so any change that touches existing functions must
fix or preserve the compile state. Do not be surprised by stub/empty switch cases
(e.g. `case "run":` in `testEventHandler.Write`) — they are scaffolding for work
described below.

## Commands

- Build: `go build ./...` (currently fails — see known issues)
- Test: `go test ./...` (no tests exist yet)
- Vet: `go vet ./...` (not configured; `go vet` flags bare errors passed to slog in
  the `github.com/sirkon/errors` ecosystem — see `.contexts/ERRORS-sirkon.md`)
- There is no Makefile, no CI config, no lint setup, and no `cmd/` entrypoint; this
  is a library only.

## Layout

- `internal/benchmark/benchmark.go` — `Run(filter, path string)` starts
  `go test -run '^$' -bench <filter> -json <path>` as a subprocess with
  `cmd.Stdout = &testEventHandler{}`. Defines the public data model:
  `RunResult{OS, Arch, Package, CPU, Results}` and
  `Result{Name, Iterations, NsPerOp, BytesPerOp, AllocsPerOp, HasMem, HasAllocs}`.
  `Run` returns `([]string, error)` and is currently a stub (no return statement).
- `internal/benchmark/test_event_handler.go` — `testEventHandler` implements
  `io.Writer`; splits stdout on `\n` (`var nl = []byte("\n")`, Go 1.26
  `bytes.SplitSeq`) and `json.Unmarshal`s each line into `testEvent` (Time, Action,
  Package, Test). Handles `run`/`start` actions today; everything else (benchmark
  results, `output` events carrying os/arch/cpu) is the next step. Incomplete —
  missing return.
- `internal/benchmark/doc.go` — package doc ("benchmark starter and data collector").

## Intended behavior (from `.contexts/HOW-TO-RUN-BENCHMARKS.md`)

1. Build a filter regex (filter builder planned, not yet written).
2. Run `go test -run '^$' -bench <expr> -json <path>` in a subprocess.
3. Parse the JSON stream, show the currently running benchmark.
4. Collect: iteration count, time per pass, allocation size/count (when present), and
   run info (system, arch, package, cpu).

A reference implementation exists at `~/Sources/mine/blog/internal/benching`
(mind the typo in the doc: "Soures"). Namespacing here is deliberately
`internal/benchmark` + long prefix-free exported types (`RunResult`, `Result`), so
new public API should follow the same stutter-free style.

## Conventions and gotchas

- **Errors**: annotation, logging, and returning follow the strict rules in
  `.contexts/ERROR-PROCESSING.md` (project-wide, not optional): never return an
  error you logged, annotate outer errors in any function with 2+ error-return
  sites, annotations describe the action (`open file:`) and must be unique within a
  function, never annotate in recursive functions, boundary logs report the failure
  openly ("failed to …").
- **Error library**: use `github.com/sirkon/errors` (mutable append-only chains,
  fluent context setters `Str/Int/…`), *not* plain `fmt.Errorf` chains — see
  `.contexts/ERRORS-sirkon.md`. Do not compare `*Error` instances or use them as
  sentinels; use `errors.NewSentinel`. Context keys are kebab-case
  (`"is-wrap-layer"`). `Stg` renders eagerly at attach time.
- **Go version**: `go 1.26.2` in `go.mod`; `bytes.SplitSeq` (iterator-based) is
  already in use, so newer stdlib iterator APIs are fair game.
- **go.mod state**: `github.com/sirkon/errors` is marked `// indirect` (it is
  actually imported — `go mod tidy` will want to promote it) and
  `github.com/sirkon/message` is unused (tidy will drop it). `go.sum` exists but is
  untracked. Don't run `go mod tidy` unless asked; if you do, expect these two
  changes.
- **JSON test events**: only the 5 core `go test -json` fields are modeled so far
  (`Time`, `Action`, `Package`, `Test`); `Output` payloads (`Action: "output"`) are
  where os/arch/cpu land and are not parsed yet. All fields are capitalized to match
  the `go test -json` schema exactly.
- No tests, no benchmarks of the runner itself, no linters — add tests when writing
  new behavior; keep the package self-contained under `internal/`.

## Repository state

Single commit ("Initial commit"); everything is uncommitted/staged work in progress.
`.gitignore` is the standard Go template (binaries, test binaries, coverage
artifacts, vendor, editor dirs).