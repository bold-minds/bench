# bench

[![tests](https://github.com/bold-minds/bench/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/bold-minds/bench/actions/workflows/test.yaml)
[![coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/clairevnext/87fb325ee9705dec6c0710549fa4e6aa/raw/coverage.json)](https://github.com/bold-minds/bench/actions/workflows/test.yaml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bold-minds/bench.svg)](https://pkg.go.dev/github.com/bold-minds/bench)
[![License: MIT](https://img.shields.io/github/license/bold-minds/bench)](LICENSE)

Keeps per-package benchmark history in git and renders it as markdown; use
[benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) for
statistical A/B comparison.

## Why

`go test -bench` prints numbers and forgets them. bench runs the benchmarks
of every package that has them, appends the results to a
`.benchmarks.yaml` file next to the package, and writes a `benchmarks.md`
with the latest numbers and each benchmark's history. Both files are meant
to be committed, so a pull request shows how its benchmarks moved.

## Install

```bash
go install github.com/bold-minds/bench/cmd/bench@latest
```

Requires Go 1.24 or later. `bench version` prints the installed module
version.

## Quick start

Run from the root of a Go module:

```bash
bench init     # optional: writes a commented .bench.yaml
bench run      # run every package's benchmarks and print a table; writes nothing
bench sync     # run them, append to .benchmarks.yaml, write benchmarks.md
bench render   # rewrite benchmarks.md from .benchmarks.yaml without running anything
```

`bench run BenchmarkGenerate` in a checkout of
[bold-minds/id](https://github.com/bold-minds/id) (Intel Core Ultra 9
275HX, Go 1.26.0, linux/amd64):

```text
github.com/bold-minds/id
             Benchmark  ns/op  B/op  allocs/op
             ---------  -----  ----  ---------
  BenchmarkGenerate-24  86.73    48          2
```

After two `bench sync` runs, the `benchmarks.md` it writes starts like this
(excerpt; it lists all 13 benchmarks):

```markdown
# github.com/bold-minds/id Benchmarks

## Latest Results

| Benchmark | ns/op | B/op | allocs/op |
|-----------|------:|-----:|----------:|
| BenchmarkAge-24 | 49.08 | 0 | 0 |
| BenchmarkAnalyzeIDs-24 | 2767.0 | 4536 | 4 |
| BenchmarkCompare-24 | 21.41 | 0 | 0 |
| BenchmarkGenerate-24 | 87.93 | 48 | 2 |
| BenchmarkGenerateBatch-24 | 8614.0 | 6592 | 201 |

## Historical Comparison

### BenchmarkGenerate-24

| Date | ns/op | B/op | allocs/op | Delta ns/op |
|------|------:|-----:|----------:|------------:|
| 2026-12-08 | 87.22 | 48 | 2 | - |
| 2026-12-08 | 87.93 | 48 | 2 | +0.8% |
```

The page ends with the `go test` command that reproduces the numbers and
the last-updated date.

## Commands

| Command | What it does |
|---------|--------------|
| `bench run [target]` | Runs the benchmarks and prints the results. Writes no files. `--output`/`-o` picks `table` (default), `json` or `raw` (the `go test` output unchanged). |
| `bench sync [target]` | Runs the benchmarks, appends one entry per result to each package's `.benchmarks.yaml`, and rewrites its `benchmarks.md`. |
| `bench render [target]` | Rewrites `benchmarks.md` from the existing `.benchmarks.yaml` files. `--template`/`-t` uses a different template for this run. Packages with no data are skipped. |
| `bench init` | Writes a `.bench.yaml` with every setting commented out. Refuses to overwrite an existing one. |
| `bench version` | Prints the version. |

Flags for every command:

| Flag | Short | Description |
|------|-------|-------------|
| `--config` | `-c` | Extra config file, applied last (see [Configuration](#configuration)). It must exist. |
| `--dry-run` | | Print what the command would do (the packages, or for `init` the file), then stop. |
| `--recursive` | `-r` | Treat a package target as `<dir>/...`. |
| `--verbose` | `-v` | Progress on stderr: how many packages were found (`run` also lists them), and which `render` skipped. |

### Targets

| Target | Packages |
|--------|----------|
| none, or `all` | Every package under the current directory that has a benchmark |
| `internal/scope` | That one directory; an error if it has no benchmarks |
| `internal/...` (or `internal -r`) | Every package with benchmarks under that directory |
| `BenchmarkFoo` | Every package that declares `func BenchmarkFoo(`, running only that benchmark |

A package "has a benchmark" if one of its `_test.go` files contains a line
starting with `func Benchmark`. Hidden directories, `vendor` and
`testdata` are skipped.

## Files

```text
your-module/
  .bench.yaml            # optional config
  internal/scope/
    bench_test.go        # your benchmarks
    .benchmarks.yaml     # history, written by sync (commit it)
    benchmarks.md        # report, written by sync and render (commit it)
```

`.benchmarks.yaml`, as `sync` writes it (excerpt from the run above):

```yaml
package: github.com/bold-minds/id
last_updated: 2026-12-08
benchmarks:
    BenchmarkGenerate-24:
        - date: "2026-12-08"
          ns_op: 87.22
          b_op: 48
          allocs_op: 2
        - date: "2026-12-08"
          ns_op: 87.93
          b_op: 48
          allocs_op: 2
```

Benchmarks are sorted by name, so re-running `sync` gives small diffs.

## Configuration

Settings are read from these files in order; a setting in a later file
replaces the same setting in an earlier one (`packages` entries are
merged by directory):

1. `~/.bench.yaml`
2. `.bench.yaml` in the current directory
3. the file given with `--config`

| Key | Default | Meaning |
|-----|---------|---------|
| `benchmark_flags` | `["-benchmem", "-count=1"]` | Extra flags for `go test`. bench always adds `-bench=<pattern> -run=^$`. A list here replaces the default list. |
| `output_format` | `table` | Default `--output` for `run`: `table`, `json` or `raw`. |
| `history_cap` | `20` | Entries kept per benchmark; older ones are dropped. `0` keeps all. |
| `date_format` | `2006-01-02` | Go time layout for the `date` of new entries. |
| `default_template` | built-in | Template file for every package's `benchmarks.md`. |
| `packages.<dir>.template` | | Template file for one package, by its directory relative to the module root, e.g. `internal/scope`. Wins over `default_template`. |

```yaml
benchmark_flags: ["-benchmem", "-count=1", "-benchtime=2s"]
history_cap: 50
packages:
  internal/scope:
    template: docs/scope-bench.md.tmpl
```

Template paths are relative to the directory bench runs in.

### Templates

Templates use Go's [text/template](https://pkg.go.dev/text/template); the
built-in one is
[internal/render/default.md.tmpl](internal/render/default.md.tmpl). A
template receives:

| Field | Type |
|-------|------|
| `.Package` | import path |
| `.LastUpdated` | date of the last `sync` |
| `.Latest` | one entry per benchmark, sorted by name: `.Name`, `.NsOp`, `.BOp`, `.AllocsOp` |
| `.Benchmarks` | one per benchmark, sorted by name: `.Name` and `.Entries`, each with `.Date`, `.NsOp`, `.BOp`, `.AllocsOp`, `.DeltaNsOp` (percent change from the previous entry; nil for the first) |

and two functions: `formatFloat` (two decimals, or one for whole numbers)
and `formatDelta` (`+12.5%`, `-3.0%`, or `-` for nil).

## Limitations

- **Not a statistics tool.** Each `sync` stores what `go test` printed;
  the delta column compares two single runs and moves with machine noise.
  For "did this change make it faster?", run both versions with
  `-count=10` and compare them with benchstat.
- **Names include the CPU count.** `go test` appends `-GOMAXPROCS` to
  benchmark names (`BenchmarkGenerate-24`), so results from machines with
  different core counts are kept as different benchmarks.
- **Three metrics.** Only ns/op, B/op and allocs/op are recorded; MB/s and
  `b.ReportMetric` values are not.
- **Every sample is an entry.** With `-count=N` in `benchmark_flags`, `sync`
  appends N entries per benchmark.
- **No regression gate.** bench records and reports; it never fails a build
  because a number got worse.
- **Runs where you are.** bench works on the current directory and does not
  look for the module root.

## License

MIT. See [LICENSE](LICENSE).
