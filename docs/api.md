# CLI reference

elf has no network API; its public interfaces are the command line and the runner wire protocol. Every command accepts `-c, --config-file <path>` and `-h, --help`; `elf --version` prints version and commit.

## Commands

| Command | Purpose | Key flags |
|---|---|---|
| `elf add aoc (<url> \| <year> <day>)` | Add an Advent of Code puzzle | `-l/--lang`, `-I/--force-input` |
| `elf add euler <number>` | Add a Project Euler problem | `-l/--lang` |
| `elf download (<url> \| <year> <day>)` | Deprecated alias of `add aoc` | |
| `elf solve <exercise>` | Run tests, then each Part | `-l/--lang`, `-X/--no-test`, `-i/--input-file`, `-t/--timeout`, `--plain`, `--json` |
| `elf test <exercise>` | Run the exercise's test cases | `-l/--lang`, `-t/--timeout`, `--plain`, `--json` |
| `elf benchmark <exercise>` | Time every implementation, write `benchmark.json` | `-n/--num` (default 10), `-t/--timeout`, `--plain`, `--json` |
| `elf visualize <exercise>` | Run the Visualize part | `-l/--lang`, `-o/--outdir`, `-t/--timeout`, `--plain`, `--json` |
| `elf analyze <dir>` | Graph benchmark data (exercise → box plot, year → line graph) | `-g/--graph` (default `<dir>/run-times.png`) |
| `elf encrypt <exercise>` | Seal the Solution Set to `.age` files | |
| `elf decrypt <exercise>` | Restore from `.age` files | `-i/--identity`, `-f/--force` |
| `elf config check \| init [--global] \| update-token [-t TOKEN]` | Manage configuration | |
| `elf runners list \| install [-f]` | Inspect / install runner templates | |
| `elf completion <shell>`, `elf man` | Shell completions, man page | |

`--timeout`: a Go duration; `0` or negative disables the timeout; omitted uses `task.timeout`.

## Runner wire protocol

One JSON object per line. Defined in `pkg/protocol/protocol.go`.

```jsonc
// elf → runner
{"task_id": "t1", "part": 1, "input": "<puzzle input>", "output_dir": ""}
// runner → elf
{"task_id": "t1", "ok": true, "output": "1234", "duration": 0.00042}
```

| Field | Notes |
|---|---|
| `part` | `1` PartOne, `2` PartTwo, `3` Visualize. Stable; never renumber. |
| `output_dir` | Set for Visualize tasks only (omitted otherwise). |
| `duration` | Seconds, float, measured by the runner. |

A runner process that exits unexpectedly yields an error result rather than hanging elf.

## Errors

| Condition | Behavior |
|---|---|
| No runner descriptor for language | `ErrNoRunner`, message points to `elf runners install` |
| Config load failure | Command exits non-zero before any domain work |
| Task timeout | Reported as a timed-out result; runner is restarted for later tasks |
| Euler number not found on site | Hard error; site unreachable → `Untitled` placeholder |
| Empty AoC input | Rejected (bad token fails loudly) |
