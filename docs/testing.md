# Testing

## Running

```bash
mise run test                              # gotestsum -race, coverage → bin/coverage.out
mise run cover                             # HTML + per-function coverage (bin/coverage.html)
go test -run TestName ./pkg/exercise       # single test
mise run dev                               # generate, mock, lint, test, snapshot — use before finishing a change
```

`mise run test` depends on `generate` and waits for `mock`, and excludes `/mocks` packages. CI (`.github/workflows/build.yml`) runs it on a Linux/macOS matrix, then a diff check that fails if generated files (stringer output, mockery mock, `gomod2nix.toml`) are stale.

## What is covered (~75 test files)

| Area | Style |
|---|---|
| `pkg/exercise` | Table-driven unit tests over a fake filesystem (afero) and HTTP fixtures (`httpmock`); golden files under `testdata/golden`; cached pages/inputs under `testdata/pages`, `testdata/inputs`, `testdata/testCache`; fake exercises under `testdata/exercises`. Shared fixtures in `helpers_test.go`. Files mirror source files. |
| `pkg/runners`, `pkg/protocol` | Lifecycle, token substitution, crashed/hung subprocess handling |
| `pkg/app` | Domain operations end to end with a real `App` |
| `pkg/analyze` | Graph data, scope detection, consistency calculations |
| `pkg/secret` | age round trips with SSH recipients |
| `internal/render` | Plain/Live/JSON renderers driven by synthetic event streams |
| `cmd/*` | Command construction and the `makeConfig` error path only |

## Conventions

- `cmd/` tests are **internal** (`package solve`, not `solve_test`) to reach `runXxxCmd` and `makeConfig`; they restore `makeConfig` and flag variables in `t.Cleanup`.
- pflag gotcha: `StringVarP(&v, …)` resets `v` to its default on construction, so set package-level flag variables **after** calling `GetXxxCmd()`.
- Domain behavior is tested in `pkg/*`, not through Cobra.
- Prefer hand-rolled fakes for interfaces defined in this repo. The only mockery mock is `mocks/runners/mock_Runner.go`, configured in `.mockery.yaml`.
- huh/bubbletea tests: send a `WindowSizeMsg` before asserting on view output.

## Lint as part of verification

`mise run lint` (read-only, CI) and `mise run lint-fix` (local). Recurring gotchas: `noctx` (use `exec.CommandContext`), `govet shadow` (rename inner `err`), `mnd` (named constants for magic numbers).

## Coverage

`codecov.yml` sets an 80% project target with 5% threshold, informational only, and reports per-component status for `cli`, `app`, `exercise`, `runners`, `render`, `analyze` and `secret`.
