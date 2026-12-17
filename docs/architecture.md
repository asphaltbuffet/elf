# Architecture

## Overview

`elf` is a single Go binary (Cobra CLI, rendered with `fang`) that manages programming-challenge **Exercises** (Advent of Code *Puzzles*, Project Euler *Problems*). It scaffolds them on disk, executes solutions in any language through out-of-process **Runners**, benchmarks them, and graphs the results.

The domain vocabulary (Exercise, Kind, Runner, Task, Part, Solution Set, …) is defined in [`CONTEXT.md`](../CONTEXT.md); this document describes how the pieces fit together.

## Layers

```
main.go ──► cmd/ (Cobra commands: flags, presentation wiring)
              │  calls exactly one method on
              ▼
          pkg/app.App ── owns fs, logger, resolved config, runner registry
              │  builds
              ▼
   pkg/exercise  pkg/analyze  pkg/secret      (domain)
              │
              ▼
   pkg/runners ◄──JSON over stdin/stdout──► language subprocess
   pkg/protocol (wire types)

   internal/render  ◄── tasks.Event stream ── domain operations
```

| Layer | Package | Responsibility |
|---|---|---|
| CLI | `cmd/*` | One package per command. Parses flags, builds an `App`, calls a domain method, hands events to a renderer. No domain interfaces or factories except the `makeConfig` seam. |
| Application | `pkg/app` | `App` holds infrastructure that is invariant for the process lifetime (filesystem via afero, logger, `config.Config`). Exposes `Solve`, `Test`, `Benchmark`, `Visualize`, `Add`, `AddProblem`, `Analyze`, `Encrypt`, `Decrypt`. Also `RegisterRunners`. |
| Domain | `pkg/exercise` | Exercise values, `Adder`/problem adder, `pageFetcher`, `exerciseScaffold`, solver, tester, benchmarker, visualizer. |
| Domain | `pkg/analyze` | Reads persisted `benchmark.json` data and draws box plots / line graphs with gonum/plot. |
| Domain | `pkg/secret` | age encryption of the **Solution Set** using SSH keys as recipients. |
| Execution | `pkg/runners`, `pkg/protocol` | Runner lifecycle, descriptor-driven runners, token substitution, wire types. |
| Presentation | `internal/render` | Event-stream renderers: `Live` (bubbletea v2), `Plain`, and JSON. |
| Config | `pkg/config` | Viper-backed config: file, `ELF_*` env vars, defaults, validation. |

## Data flow: `elf solve 2024/01`

1. `cmd/solve` loads config through `makeConfig`, creates an `App` and calls `App.Solve`.
2. `App` loads the **Exercise** from `info.json`, looks up the language in the **Runner Registry**, and constructs a Runner from its **Runner Descriptor**.
3. The exercise runs tests (unless `--no-test`), then one **Task** per declared **Part**. Each task goes through `Runner.Run` with a per-task timeout.
4. The domain emits `tasks.Event` values (Planned / Started / Finished) through a callback.
5. `render.Run` feeds those events to the selected renderer and returns `([]tasks.Result, error)`.
6. `cmd/` prints the final report; the Runner is cleaned up (build artifacts removed).

## Runner system

Languages are **not compiled into elf**. Each `[[runner]]` table in `elf.toml` is a `RunnerDescriptor` (`pkg/runners/descriptor.go`):

- `key` — registry key and the exercise subdirectory name (e.g. `py`)
- `prepare` — optional wrapper `template_path`, `wrapper_ext`, `wrapper_subdir`, `template_vars`, ordered `build_commands`, `cleanup_paths`
- `open` — either `interpreter` + `args`/`env`, or a compiled `binary`

Lifecycle: **Prepare → Open → Run → Close → Cleanup** (ADR-0003). Fields are templated with tokens such as `{exercise_dir}`, `{lang_dir}`, `{wrapper_file}`, `{binary_file}`, `{year}`, `{day}`, `{title}` and `{rel_exercise_dir}`.

The subprocess speaks line-delimited JSON on stdin/stdout, defined in `pkg/protocol`:

```json
{"task_id":"…","part":1,"input":"…","output_dir":"…"}      // Task  (elf → runner)
{"task_id":"…","ok":true,"output":"…","duration":0.0012}   // Result (runner → elf)
```

`Part` values (1 = PartOne, 2 = PartTwo, 3 = Visualize) are wire-stable. Built-in wrapper templates (Go, Python, Rust, C#, Bash, Lua, Fortran 77) are embedded and written out by `elf runners install`.

## Presentation as an event stream

All output modes are views over one lifecycle stream (ADR-0010):

- **Live** — bubbletea v2 TUI with spinner and elapsed timer; benchmarks show one progress bar per (Runner, Part) (ADR-0011).
- **Plain** — settled lines, ANSI stripped via `colorprofile` on non-TTY; forced with `--plain`.
- **JSON** — machine-readable output with `--json`.

`render.New` chooses Live unless `--plain` or the output is not a TTY.

## Exercise creation

`Adder` (AoC) and the problem adder (Euler) obtain an `Exercise`, then hand it to the **Exercise Scaffold**:

- `pageFetcher` fetches puzzle HTML and input from adventofcode.com with an on-disk cache; empty input is rejected so a bad token fails loudly.
- The Euler path derives the title from projecteuler.net; if the site is unreachable it falls back to "Untitled".
- `exerciseScaffold` writes `info.json`, input, README and rendered language templates, reporting each file as Added / Skipped / Replaced.

## Concurrency and process handling

A runner subprocess is reaped by a single goroutine that closes an `exited` channel (`pkg/runners/comm.go`), so a crashed child cannot hang the parent. Per-task timeouts are applied at call sites (ADR-0009); a timed-out runner is restarted.
