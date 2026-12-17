# Installation

## Prerequisites

- Toolchains for each language you want to run (Go, Python, Rust, …); elf does not install them.
- An Advent of Code session token (only for `add aoc`).
- To build from source: Go 1.27.4 (see `go.mod`) and [mise](https://mise.jdx.dev). Nix is optional.

## From a release

Download from [GitHub Releases](https://github.com/asphaltbuffet/elf/releases) (Linux, macOS, Windows binaries, shell completions for bash/fish/zsh, man page) and put `elf` on your `PATH`.

## With Nix

```bash
nix run github:asphaltbuffet/elf/v0.7.2
nix run github:asphaltbuffet/elf/v0.7.2 -- solve exercises/2024/01-…
nix profile install github:asphaltbuffet/elf/v0.7.2
```

The flake advertises the `asphaltbuffet` Cachix cache, so prebuilt binaries are substituted when available.

### As a flake input (overlay)

```nix
{
  inputs.elf.url = "github:asphaltbuffet/elf/v0.7.2";
  # nixpkgs.overlays = [ elf.overlays.default ];  → pkgs.elf
}
```

### Home-Manager module

```nix
{
  nixpkgs.overlays = [ elf.overlays.default ];
  imports = [ elf.homeManagerModules.default ];
  programs.elf = {
    enable = true;
    settings = { language = "go"; advent.dir = "exercises"; };
    # Prefer the env var: settings.advent.token ends up in the world-readable Nix store.
    ELF_ADVENT_TOKEN = "your-session-token";
  };
}
```

| Option | Type | Default | Description |
|---|---|---|---|
| `enable` | bool | `false` | Install elf and generate config |
| `package` | package | `pkgs.elf` | Package to install |
| `settings.language` | string | `"go"` | Default language |
| `settings.input-file` | string | `"input.txt"` | Default input file name |
| `settings.task-timeout` | string | `null` | Per-task timeout, e.g. `"30s"`; null = elf default (2m) |
| `settings.config-dir` / `settings.cache-dir` | string | `null` | Override XDG locations |
| `settings.advent.token` | string | `""` | Session token (written to TOML; prefer env var) |
| `settings.advent.dir` | string | `"exercises"` | AoC exercise directory |
| `settings.runners` | list | `[]` | Runner descriptors, one `[[runner]]` block each |
| `ELF_ADVENT_TOKEN`, `ELF_LANGUAGE` | string | `null` | Set the matching env vars |

## From source

```bash
git clone https://github.com/asphaltbuffet/elf && cd elf
mise trust && mise install      # pins golangci-lint, mockery, stringer, gotestsum, gomod2nix, changie
mise run generate               # stringer
mise run build                  # → dist/elf with version ldflags
./dist/elf --version
```

With Nix: `nix develop` provides Go, mise and gomod2nix.

## First-run setup

```bash
elf config init --global        # writes elf.toml in the user config directory
elf config update-token         # prompts for the AoC session cookie value
elf runners install             # writes wrapper templates, prints [[runner]] blocks
```

Paste the printed `[[runner]]` blocks into `elf.toml`. Without a descriptor for a language, elf fails with `ErrNoRunner` and points at `elf runners install`.

Config locations:

| OS | Config | Cache |
|---|---|---|
| Linux | `$XDG_CONFIG_HOME/elf/elf.toml` or `~/.config/elf/elf.toml` | `$XDG_CACHE_HOME/elf` or `~/.cache/elf` |
| macOS | `~/Library/Application Support/elf/elf.toml` | `~/Library/Caches/elf` |
| Windows | `%AppData%\elf\elf.toml` | `%LocalAppData%\elf` |

An `elf.toml` in the working directory is also read.

## Verify

```bash
elf --version
elf config check                # prints and validates the effective configuration
elf runners list                # shows configured runners and whether template files exist
```
