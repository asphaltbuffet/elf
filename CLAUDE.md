# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## TODO

- [ ] Migrate internal mockery-generated mocks toward hand-rolled fakes (prefer fakes for interfaces defined within this codebase; reserve mockery for external dependencies)

## Issue Tracker

Issues live in GitHub Issues at `github.com/asphaltbuffet/elf`. Use the `gh` CLI for all operations.

## Important

- This project uses **jj** (Jujutsu) for version control, not git. Use `jj file track` instead of `git add`.
- Nix flakes only see VCS-tracked files. New files must be tracked with `jj file track` before `nix build` can use them.
- Use `mise exec --` to run mise-managed tools (e.g. `mise exec -- gomod2nix generate`) from non-activated shells.
- `gomod2nix` is a mise `go:` tool (built from source — it ships no prebuilt binaries, so no aqua/ubi backend). On NixOS the built binary hardcodes a `/nix/store` glibc interpreter that breaks after `nix-collect-garbage` (`cannot execute: required file not found`); fix by force-reinstalling the pinned version: `mise install -f "go:github.com/nix-community/gomod2nix@1.7.0"`. The `nix-hash` task resolves the binary via `mise which`, so a devShell gomod2nix on PATH is not used.

## Build and Development Commands

This project uses [mise](https://mise.jdx.dev) for tool management and task running.

```bash
mise run test        # Run tests with gotestsum (generates coverage in bin/coverage.out)
mise run lint        # Run golangci-lint (read-only, used in CI)
mise run lint-fix    # Run golangci-lint with auto-fix (use locally to apply fixes)
mise run generate    # Run go generate (stringer)
mise run mock        # Generate mocks with mockery
mise run build       # Build to dist/
mise run snapshot    # Build release snapshot with goreleaser
mise run update-deps # Update direct dependencies to latest (then mod-tidy → nix-hash)
mise run dev         # Full dev pipeline: generate, mock, lint, test, snapshot
```

CI mirrors the sibling repos wherefolk (CI mechanics, tool pinning) and wherehouse (packaging); elf-only jobs (Nix build, Cachix push, inline govulncheck) are commented in the workflows. Tools whose output is committed or diff-checked are pinned exactly in `mise.toml`; golangci-lint's pin must match `version:` in `build.yml`.

Always use `mise run dev` for full verification (generate, mock, lint, test, snapshot), not just `go test`/`go build`.

Run a single test:
```bash
go test -run TestFunctionName ./path/to/package
```

## Architecture

**elf** is a CLI tool that helps manage programming challenge exercises (Advent of Code, Exercism). It downloads challenges, runs solutions in multiple languages, and benchmarks implementations.

### Core Packages

- **cmd/**: Cobra CLI commands (solve, test, benchmark, download, analyze)
- **pkg/exercise/**: Exercise management - downloading, solving, testing, benchmarking
- **pkg/config/**: Configuration management via Viper - handles config files, environment variables (ELF_* prefix), and defaults
- **pkg/runners/**: Language runner abstraction - executes solutions in Go (`go/`) or Python (`py/`) subdirectories
- **pkg/tasks/**: Task types (Solve, Test, Benchmark, Visualize) and result handling
- **pkg/analyze/**: Benchmark analysis and graph generation
- **internal/render/**: Event-stream rendering — `Renderer` interface, `Plain` (non-TTY) and `Live` (bubbletea/v2 TUI) renderers, `Run` driver, TTY auto-detect and `--plain` override (see ADR-0010)
- **internal/buildmeta/**: Build metadata (`Version`, `GitCommit`, `BuildDate`) injected via `-ldflags -X` by goreleaser, the mise `build` task, and `flake.nix`; rendered by fang's `--version`. Not named `version` (revive: clashes with stdlib `go/version`)
- **internal/utilities/**: Internal string helpers

### `pkg/exercise/` File Organization

The largest package splits files by responsibility:

| File | Contents |
|------|----------|
| `advent.go` | `Exercise` struct, constructor, options, `loadInfo` |
| `solver.go` | `Solve`, `runMainTasks`, `makeMainTasks` |
| `tester.go` | `Test`, `runTests`, `makeTestTasks` |
| `result.go` | `buildResult` (pure data), `timeoutResult`, `restartRunner`, `runWithTimeout`, `testTask` type, scaffold `RenderReport` |
| `benchmarker.go` | `Benchmarker` struct, `NewBenchmarker`, `Benchmark`, `runBenchmark`, `NormalizationFactor` |
| `benchmarker_data.go` | `BenchmarkData`, `ImplementationData`, `PartData` types, `calculateMetrics` |
| `adder.go` | `Adder` struct (the Exercise Adder orchestrator), `NewAdder`, options, `validate`, `Add`, `assemble`, URL parsing, path resolution |
| `page_fetcher.go` | `pageFetcher` (the Page Fetcher), `newPageFetcher`, `fetchPage`/`fetchInput`, cache helpers (`getCachedPage`, `downloadPage`, `getCachedInput`, `downloadInput`) |
| `exercise_scaffold.go` | `exerciseScaffold` (the Exercise Scaffold), `go:embed` templates, `write`, `writeInputFile`, `writeInfoFile`, `addTemplatedFile` |
| `helpers_test.go` | Shared test fixtures: `setupTestCase`, `setupSubTest`, `FileExists`, `goldenValue`, package-level vars (`testFs`, `testAdder`) |

Note: `newExerciseFromSource` (Exercise-from-download construction) lives in `advent.go` alongside `loadInfo` (Exercise-from-disk), since both produce an `Exercise` value from a source.

Test files mirror source files (e.g., `page_fetcher_test.go` tests HTTP/caching functions).

### Exercise Structure

Exercises follow this directory layout:
```
exercises/<year>/<day>-<title>/
├── info.json      # Metadata (year, day, title, URL)
├── input.txt      # Puzzle input
├── README.md      # Problem description
├── go/            # Go implementation
│   └── exercise.go
└── py/            # Python implementation
    └── exercise.py
```

### Runner System

The `runners.Runner` interface abstracts language execution. Each runner (Go, Python) implements Start/Stop/Run/Cleanup methods. Solutions communicate results back via a standardized protocol in `pkg/runners/comm.go`.

### Rendering Architecture

The `internal/tui/` package was removed entirely (see ADR-0010). Presentation is now handled by the event-stream renderer in `internal/render/`.

| File | Purpose |
|------|---------|
| `render.go` | `Renderer` interface (`Handle`/`Close`), `Header` struct, `isTTY`, `New` factory |
| `plain.go` | `Plain` — non-TTY renderer; writes settled lines to `io.Writer`; wraps writer with `colorprofile.NewWriter` to strip ANSI on non-TTY |
| `live.go` | `Live` — bubbletea/v2 model with spinner + live elapsed timer, settles rows on `EventFinished` |
| `driver.go` | `Run` — drives a `tea.Program` (Live path) or direct calls (Plain path); returns op results |
| `styles.go` | Shared lipgloss v2 styles (`StatusStyle`, `TimeStyle`, `HeaderStyle`, etc.) |

**Key patterns:**
- Domain emits `tasks.Event` (Planned/Started/Finished) via a `cb func(tasks.Event)` callback.
- `render.Run` feeds events into the renderer and returns `([]tasks.Result, error)` from the domain operation.
- `New(w, h, plain)` auto-selects Plain vs Live: `plain==true` or non-TTY → Plain; otherwise → Live.
- Non-TTY output is wrapped with `colorprofile.NewWriter` in `NewPlain` to strip ANSI escape sequences.
- Header box is omitted when `Header.Year==0` (no exercise metadata) in both Plain and Live.
- `--plain` flag on solve/test/benchmark forces the Plain renderer regardless of TTY state.

### Configuration

Configuration uses Viper with:
- Config file: `elf.toml` in current dir or `~/.config/elf/`
- Environment: `ELF_ADVENT_TOKEN`, `ELF_LANGUAGE`
- Cache: `~/.cache/elf/` (or platform equivalent)

### Testing Cobra Commands

Every `cmd/` package constructs a real `App` and calls a domain method on it directly — `Solve`, `Test`, `Benchmark`, `Visualize`, `Add` (download), `Analyze` (analyze). `cmd/` packages define **no domain interfaces and no domain factory variables** (see ADR-0014). Domain behavior is tested where it lives (`pkg/app`, `pkg/exercise`, `pkg/analyze`); `cmd/` tests cover command construction and the `makeConfig` error path only.

The **one** sanctioned `cmd/` factory variable is `makeConfig`, present in every command so tests can stub configuration without touching the real filesystem/env:
```go
// makeConfig is the sanctioned config seam (not a domain seam).
var makeConfig = func(cf string) (config.Config, error) {
    return config.NewConfig(config.WithFile(cf))
}
```

Each `cmd/` test file is an **internal test** (`package solve`, not `package solve_test`) for access to unexported `runXxxCmd` and `makeConfig`, restores `makeConfig` + flag vars via `t.Cleanup`, and swaps `makeConfig` to exercise the config-error path.

**pflag gotcha**: `StringVarP(&variable, ...)` sets the variable to the default value immediately. In tests, always set package-level flag variables **after** `GetXxxCmd()`, not before.

The only mockery-generated mock is `mocks/runners/mock_Runner.go` (committed; CI's diff check fails if it is stale).

### Code Generation

- **stringer**: Generates String() methods for enums (`//go:generate stringer`)
- **mockery**: Generates test mocks (configured in `.mockery.yaml`)

### Linter Gotchas

- `noctx`: Use `exec.CommandContext(ctx, ...)` not `exec.Command(...)` — even with `context.Background()`
- Adding `func` fields to structs breaks `==` comparison — use field-level zero checks instead
- `govet shadow`: inner `:=` shadowing outer `err` is caught — rename inner variable (e.g., `graphErr`)
- `mnd`: Extract magic numbers to named constants, even for visual widths/padding

### Shell Tooling — `sd` Newline Limitation

`sd` does **not** match across newlines. A pattern like `'foo,\n'` silently matches nothing (exits 0, no change). Always write patterns that match within a single line:

```bash
# Wrong — \n never matches, silent no-op
sd 'SomeField:\s+pkg\.SomeType\w+,\n' '' file.go

# Right — omit the \n; accept that a blank line may remain
sd 'SomeField:\s+pkg\.SomeType\w+,' '' file.go
```

If you need to remove an entire line (including the newline), use the `Edit` tool instead of `sd`.

### Nix Flake

- Uses `gomod2nix` with `buildGoApplication` (not `buildGoModule`)
- `gomod2nix.toml` is the dependency lockfile — regenerate with `mise run nix-hash` or `gomod2nix generate`
- Source filtering via `lib.fileset` — only `.go` files, `go.mod`, `go.sum`, `gomod2nix.toml`, and `go:embed` templates (`pkg/exercise/templates/`, `pkg/runners/interface/`) are included
- `mod-tidy` automatically runs `nix-hash` as a post-dependency

Flake outputs:
- `packages.default` — the elf binary (per-system)
- `devShells.default` — development shell with Go, mise, gomod2nix (per-system)
- `overlays.default` — adds `pkgs.elf` to nixpkgs
- `homeManagerModules.default` — home-manager module (`nix/home-manager.nix`) providing `programs.elf.*` options

#### Home-Manager Module

- Located at `nix/home-manager.nix`, options live under `programs.elf`
- Option defaults mirror `pkg/config/defaults.go` — keep them in sync when defaults change
- `config-dir` and `cache-dir` default to `null` (omitted from TOML) so elf's runtime XDG logic applies
- Config file generated via `pkgs.formats.toml {}` and placed at `xdg.configFile."elf/elf.toml"`
- Environment variables (`ELF_ADVENT_TOKEN`, `ELF_LANGUAGE`) mapped via `home.sessionVariables`

## Agent skills

### Issue tracker

Issues live in GitHub Issues at `github.com/asphaltbuffet/elf`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default label vocabulary (needs-triage, needs-info, ready-for-agent, ready-for-human, wontfix). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context layout — one `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
