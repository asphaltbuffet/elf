# elf - a helper for trivial things

<div align="center">

[![GitHub release (with filter)](https://img.shields.io/github/v/release/asphaltbuffet/elf)](https://github.com/asphaltbuffet/elf/releases)
[![go.mod](https://img.shields.io/github/go-mod/go-version/asphaltbuffet/elf)](go.mod)
[![GitHub License](https://img.shields.io/github/license/asphaltbuffet/elf)](LICENSE)

[![Common Changelog](https://common-changelog.org/badge.svg)](https://common-changelog.org)
[![wakatime](https://wakatime.com/badge/user/09307b0e-8348-4b4e-9b67-0026db3fe1f5/project/74e79fcc-61aa-4b15-835d-4b3b37346599.svg)](https://wakatime.com/@asphaltbuffet/projects/bueionwowo)
[![CodeQL](https://github.com/asphaltbuffet/elf/workflows/CodeQL/badge.svg)](https://app.codecov.io/gh/asphaltbuffet/elf)

</div>

`elf` is a helper app for Advent of Code that reduces the overhead needed to download, test, solve, and benchmark puzzles.

Currently supporting:

- [Advent of Code](https://adventofcode.com/)


## Features

- `download` challenge information with local caching
- `solve` challenge with multiple language implementations
- `test` solution with implementation-agnostic test cases
- `visualize` solution output written to disk
- `benchmark` timing across all language implementations
- `analyze` benchmark results as a graph (box plot per exercise, line graph per year)

## Requirements

- Language toolchains must be installed separately
- Advent of Code session token (see Configuration)

## Install

### From GitHub Releases

Download the latest release from [GitHub Releases](https://github.com/asphaltbuffet/elf/releases) and unpack the binary into your preferred location. Release packages include:

- Pre-built binaries for Linux, MacOS, and Windows
- Shell completions for bash, fish, and zsh
- Man pages

### Using Nix

If you have [Nix](https://nixos.org/) with flakes enabled:

```bash
# Run directly without installing
nix run github:asphaltbuffet/elf/v0.7.2

# Run a specific command
nix run github:asphaltbuffet/elf/v0.7.2 -- solve 2024/01

# Install to your profile
nix profile install github:asphaltbuffet/elf/v0.7.2
```

#### Nix Flake

Add elf to your `flake.nix` inputs and include it in your packages:

```nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    elf.url = "github:asphaltbuffet/elf/v0.7.2";
  };

  outputs = { nixpkgs, elf, ... }: {
    # Use the overlay to make elf available as pkgs.elf
    nixosConfigurations.myhost = nixpkgs.lib.nixosSystem {
      modules = [{
        nixpkgs.overlays = [ elf.overlays.default ];
        environment.systemPackages = [ pkgs.elf ];
      }];
    };
  };
}
```

#### Home-Manager Module

For declarative configuration with [home-manager](https://github.com/nix-community/home-manager), elf provides a module that manages the package, config file, and environment variables together:

```nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    home-manager.url = "github:nix-community/home-manager";
    elf.url = "github:asphaltbuffet/elf/v0.7.2";
  };

  # In your home-manager configuration:
  outputs = { nixpkgs, home-manager, elf, ... }: {
    homeConfigurations."user" = home-manager.lib.homeManagerConfiguration {
      # ...
      modules = [
        {
          nixpkgs.overlays = [ elf.overlays.default ];
        }
        elf.homeManagerModules.default
        {
          programs.elf = {
            enable = true;

            settings = {
              language = "go";
              advent.dir = "exercises";
            };

            # Recommended: set token via env var (not written to Nix store)
            ELF_ADVENT_TOKEN = "your-session-token";
          };
        }
      ];
    };
  };
}
```

Available `programs.elf` options:

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `enable` | bool | `false` | Whether to install elf and generate config |
| `package` | package | `pkgs.elf` | The elf package to install |
| `settings.language` | string | `"go"` | Default implementation language |
| `settings.input-file` | string | `"input.txt"` | Default input file name |
| `settings.task-timeout` | string | `null` | Per-task timeout in Go duration syntax (e.g. `"30s"`); null = elf default (2m) |
| `settings.config-dir` | string | `null` | Config directory (null = XDG default) |
| `settings.cache-dir` | string | `null` | Cache directory (null = XDG default) |
| `settings.advent.token` | string | `""` | AoC session token (written to TOML; prefer `ELF_ADVENT_TOKEN`) |
| `settings.advent.dir` | string | `"exercises"` | Advent of Code exercise directory |
| `settings.runners` | list | `[]` | Runner plugin descriptors (each becomes a `[[runner]]` block in `elf.toml`) |
| `ELF_ADVENT_TOKEN` | string | `null` | Set `ELF_ADVENT_TOKEN` env var |
| `ELF_LANGUAGE` | string | `null` | Set `ELF_LANGUAGE` env var |

> **Note:** The AoC session token set via `settings.advent.token` is written to a TOML file in the Nix store, which is world-readable. For secret management, prefer using the `ELF_ADVENT_TOKEN` environment variable option, or populate it via [sops-nix](https://github.com/Mic92/sops-nix) or [agenix](https://github.com/ryantm/agenix).

## Configuration

Configuration can be set via config file or environment variables (with `ELF_` prefix).

### Config File

```bash
elf config init           # Create elf.toml in current directory
elf config init --global  # Create in user config directory
elf config check          # Display and validate current configuration
elf config check -c /path/to/elf.toml  # Check a specific config file
elf config update-token   # Update Advent of Code session token interactively
elf config update-token -t "your-token"  # Update token directly
```

Files may also be managed directly. Create `elf.toml` in your working directory or the user config directory:

- Windows: `%AppData%\elf\elf.toml`
- Linux: `$XDG_CONFIG_HOME/elf/elf.toml` or `~/.config/elf/elf.toml`
- MacOS: `~/Library/Application Support/elf/elf.toml`

### Environment Variables

Environment variables override config file settings:

- `ELF_ADVENT_TOKEN` — Session token for Advent of Code (required to download inputs)
- `ELF_LANGUAGE` — Default language for solutions (e.g., `go`, `py`)

## Site-specific Details

### Advent of Code

Requires a session token to download puzzle inputs. Get your token from the `session` cookie after logging in at [adventofcode.com](https://adventofcode.com) (browser dev tools → Application → Cookies).

Set the token via:
- `config` subcommand: `elf config update-token`
- Config file: `advent.token = "your-session-token"`
- Environment: `export ELF_ADVENT_TOKEN="your-session-token"`

#### Exercise Directory Structure (Example)

```text
exercises/<year>/<day>-<title>/
├── info.json        # Puzzle metadata (year, day, title, URL)
├── input.txt        # Your puzzle input
├── README.md        # Problem description
├── <lang>/          # <lang> implementation files
│   ├── <file1>
│   ├── <...>
│   └── <file_n>
└── benchmark.json   # Benchmark results (generated)
```

## Caching

Elf caches downloaded data to reduce load on source sites. Cache locations vary by OS:

- Windows: `%LocalAppData%\elf`
- Linux: `$XDG_CACHE_HOME/elf` or `~/.cache/elf`
- MacOS: `~/Library/Caches/elf`

## Development

This project uses [mise](https://mise.jdx.dev) for tool management and task running.

### Quick Start

```bash
# Enter the development shell (if using Nix)
nix develop

# Or install mise and let it manage tools
mise trust
mise install
```

### Common Tasks

```bash
mise run dev         # Full dev pipeline: generate, mock, lint, test, snapshot
mise run test        # Run tests with coverage
mise run lint        # Lint (read-only)
mise run snapshot    # Build release snapshot for your OS (output in ./dist/)

mise tasks           # List all available tasks
```

### Nix Flake Maintenance

When Go dependencies change (e.g., after `go get` or modifying `go.mod`), the Nix flake's `vendorHash` must be updated:

```bash
mise run nix-hash    # Automatically update vendorHash in flake.nix
nix build            # Verify the build succeeds
```

The `nix-hash` task attempts a build, captures the expected hash from the error output, and updates `flake.nix` automatically.
