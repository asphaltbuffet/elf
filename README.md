# elf - a helper for trivial things

<div align="center">

[![GitHub release (with filter)](https://img.shields.io/github/v/release/asphaltbuffet/elf)](https://github.com/asphaltbuffet/elf/releases)
[![go.mod](https://img.shields.io/github/go-mod/go-version/asphaltbuffet/elf)](go.mod)
[![GitHub License](https://img.shields.io/github/license/asphaltbuffet/elf)](LICENSE)

[![Common Changelog](https://common-changelog.org/badge.svg)](https://common-changelog.org)
[![wakatime](https://wakatime.com/badge/user/09307b0e-8348-4b4e-9b67-0026db3fe1f5/project/74e79fcc-61aa-4b15-835d-4b3b37346599.svg)](https://wakatime.com/@asphaltbuffet/projects/bueionwowo)
[![CodeQL](https://github.com/asphaltbuffet/elf/workflows/CodeQL/badge.svg)](https://app.codecov.io/gh/asphaltbuffet/elf)

</div>

## 📚 Documentation

| | |
|---|---|
| [⚙️ Architecture](docs/architecture.md) | System design, components and flow |
| [📁 Structure](docs/structure.md) | Project organization and responsibilities |
| [🚀 Installation](docs/installation.md) | Requirements and steps to run the project |
| [🧠 Technical decisions](docs/decisions.md) | Trade-offs and design justifications (ADRs in [docs/adr](docs/adr)) |
| [📖 Usage guide](docs/usage.md) | Workflows, configuration, runners, encryption |
| [🔌 CLI reference](docs/api.md) | Commands, flags, runner wire protocol |
| [🧪 Testing](docs/testing.md) | How to run tests and coverage strategy |

Domain vocabulary: [CONTEXT.md](CONTEXT.md).

---

## Description

`elf` manages programming-challenge exercises: it scaffolds them, runs your solutions in several languages, benchmarks the implementations against each other, and graphs the results. It supports [Advent of Code](https://adventofcode.com/) puzzles and [Project Euler](https://projecteuler.net/) problems.

It removes the per-day busywork of fetching input, wiring a test harness, and timing solutions when you solve the same puzzle in Go, Python, Rust, C#, Bash, Lua or Fortran 77. Languages are plugged in with `[[runner]]` descriptors in `elf.toml`, so adding one needs no rebuild.

## Quick start

```bash
elf config update-token                  # AoC session cookie
elf runners install                      # write wrapper templates, print [[runner]] blocks for elf.toml
elf add aoc 2024 1 --lang go             # scaffold exercises/2024/01-<title>/
elf solve exercises/2024/01-<title> --lang go
elf benchmark exercises/2024/01-<title> -n 20
elf analyze exercises/2024/01-<title>    # run-times.png
```

Other commands: `test`, `visualize`, `add euler <n>`, `encrypt`/`decrypt`, `config`, `runners`. Add `--plain` or `--json` for non-interactive output.

## Technologies used

- **Language:** Go 1.27
- **CLI/TUI:** Cobra, fang, bubbletea v2, lipgloss v2, bubbles v2
- **Config:** Viper (TOML, `ELF_*` env vars), afero filesystem
- **Data/graphs:** gonum/plot, montanaflynn/stats
- **Crypto:** filippo.io/age with SSH recipients
- **Tooling:** mise, golangci-lint, mockery, stringer, goreleaser, changie
- **Packaging:** Nix flake (gomod2nix) with a home-manager module, Cachix cache

## Quick installation

1. Download a binary from [Releases](https://github.com/asphaltbuffet/elf/releases), or `nix run github:asphaltbuffet/elf/v0.7.2`.
2. Install the toolchains for the languages you want to run.
3. `elf config init --global && elf config update-token && elf runners install`

Details, Nix flake and home-manager options: [docs/installation.md](docs/installation.md).

## Architecture (summary)

Thin Cobra commands in `cmd/` build an `App` (`pkg/app`) and call one domain method on it. Domain packages emit a stream of lifecycle events that `internal/render` shows as a live TUI, plain text or JSON. Solutions run out of process behind a Runner interface that speaks line-delimited JSON, configured entirely by descriptors. See [docs/architecture.md](docs/architecture.md).

## Project structure

```
cmd/             Cobra commands (one package each)
pkg/app/         App: infrastructure + all domain operations
pkg/exercise/    Exercises, adding/scaffolding, solve/test/benchmark
pkg/runners/     Runner lifecycle, descriptors; pkg/protocol = wire types
pkg/analyze/     Benchmark graphs
pkg/secret/      age encryption of solutions
pkg/config/      Viper configuration
internal/render/ Live / Plain / JSON renderers
nix/             home-manager module
docs/adr/        Architecture decision records
```

Full tree: [docs/structure.md](docs/structure.md).

## Development

```bash
mise trust && mise install
mise run dev       # generate, mock, lint, test, snapshot
mise run test      # tests with coverage
```

When `go.mod` changes, `mise run mod-tidy` also regenerates `gomod2nix.toml`.
