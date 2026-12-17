# Usage

Assumes elf is installed and a runner is configured (see [installation](installation.md)).

## Typical workflow

```bash
# 1. Add a puzzle (scaffolds info.json, input.txt, README.md, <lang>/ files)
elf add aoc 2024 1
elf add aoc https://adventofcode.com/2024/day/1 --lang py

# 2. Implement the solution in exercises/2024/01-<title>/<lang>/

# 3. Test, then solve (solve runs tests first unless --no-test)
elf test  exercises/2024/01-historian-hysteria --lang go
elf solve exercises/2024/01-historian-hysteria --lang go

# 4. Benchmark every configured language that has an implementation
elf benchmark exercises/2024/01-historian-hysteria -n 20

# 5. Graph the results
elf analyze exercises/2024/01-historian-hysteria   # box plot → run-times.png
elf analyze exercises/2024                         # year line graph
```

`elf download` still works as a deprecated alias of `add aoc`.

## Project Euler

```bash
elf add euler 42        # title is fetched from projecteuler.net
elf solve euler/42
```

If the site cannot be reached, the title becomes `Untitled` and you are told to correct it. Problems have a single Part and live under `euler.dir`.

## Output modes

| Flag | Effect |
|---|---|
| *(default)* | Live TUI on a TTY, plain text otherwise |
| `--plain` | Force the plain renderer |
| `--json` | Machine-readable output (solve, test, benchmark, visualize) |

## Visualization

`elf visualize <exercise> --lang go [--outdir dir]` runs the exercise's Visualize part. The exercise decides the file name and format; output goes beside the exercise unless `--outdir` is set. elf reports the path and never opens it.

## Sharing solutions: encrypt / decrypt

```bash
elf encrypt exercises/2024/01-…     # info.json + <lang>/ → *.age siblings
elf decrypt exercises/2024/01-… -i ~/.ssh/id_work -f
```

- Recipients come from `encrypt.recipients` (SSH public keys) in `elf.toml`.
- Plaintext stays; gitignore it and commit the `.age` files. Run encrypt **after** solving, since cleanup removes build artifacts.
- `decrypt` keeps `.age` files, skips existing plaintext unless `--force`, and supports only unencrypted SSH private keys (default `~/.ssh/id_ed25519`).

## Configuration

Precedence: flags → `ELF_*` environment → `elf.toml` → defaults.

| Key | Env | Default | Meaning |
|---|---|---|---|
| `language` | `ELF_LANGUAGE` | `go` | Default language key |
| `input-file` | | `input.txt` | Input file name |
| `advent.token` | `ELF_ADVENT_TOKEN` | placeholder | AoC session cookie |
| `advent.dir` | | `exercises` | AoC tree |
| `euler.dir` | | `euler` | Euler tree |
| `task.timeout` | | `2m` | Per-task timeout |
| `encrypt.recipients` | | | SSH public keys for `encrypt` |
| `config-dir`, `cache-dir` | | XDG | Override locations |
| `[[runner]]` | | | Runner descriptors |

Get the AoC token from the `session` cookie after logging in (browser dev tools → Application → Cookies), then `elf config update-token`.

### Runner descriptor example

```toml
[[runner]]
key  = "py"
name = "Python"

[runner.prepare]
template_path = "/home/you/.config/elf/runners/python.tmpl"

[runner.open]
interpreter = "python3"
args = ["-B", "{wrapper_file}"]
env  = ["PYTHONPATH={lang_dir}/..:{lang_dir}/../../../../lib"]
```

(Shape taken from the block `elf runners install` prints; the `lib/` path assumes a shared package at the project root.)

Run `elf runners install` for working blocks for the built-in languages (Go, Python, Rust, C#, Bash, Lua, Fortran 77). Tokens: `{exercise_dir}`, `{rel_exercise_dir}`, `{dir_name}`, `{lang_dir}`, `{wrapper_file}`, `{binary_file}`, `{year}`, `{day}`, `{title}`.

## Edge cases and errors

| Symptom | Cause / fix |
|---|---|
| `no runner` error mentioning `elf runners install` | No `[[runner]]` for that language key; install and paste blocks |
| Empty input / download fails | Wrong or expired session token; `elf config update-token` |
| `add aoc` on an existing directory | Re-uses `info.json`; use `--force-input` to overwrite `input.txt` |
| Task never finishes | Per-task timeout (default 2m); `-t 30s` to shorten, `-t 0` disables it |
| Python `from py…` imports fail | Runner `PYTHONPATH` must include `{lang_dir}/..` |
| `decrypt` refuses a key | Passphrase-protected keys are unsupported |
