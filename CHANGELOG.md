# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.1] — 2026-12-08

### Fixed
- `bench version` printed `dev` for every install. It now prints the
  module version from the build info, so a binary from
  `go install github.com/bold-minds/bench/cmd/bench@v0.1.1` prints `v0.1.1`.
- `history_cap: 0` in a config file was ignored; it now keeps all entries,
  as documented.
- Benchmarks that call `b.SetBytes` or `b.ReportMetric` were stored with
  0 B/op and 0 allocs/op, because MB/s and custom metrics are printed
  between ns/op and B/op.
- `sync` could match module `example.com/m` against package
  `example.com/mx`; the module prefix must now end at a path boundary.
- On Windows, package directories never matched import paths or
  `packages:` config keys (backslashes vs. slashes).
- Errors no longer print the full usage text.

### Changed
- CI is the shared bold-minds workflow: lint (gofmt, go vet, go mod tidy,
  golangci-lint), tests on Linux, macOS and Windows with Go 1.24 and stable
  Go, a coverage floor of 85%, govulncheck, and CodeQL.
- Minimum Go is now 1.24 (was 1.22). Test binaries built by Go 1.22 abort on
  current macOS runners, and Windows runs on Go 1.22 found no benchmarks.
- README: what bench is for and what it is not (use benchstat for A/B
  comparison), real sample output, every command, flag, target and config
  key checked against the code, the template fields, and limitations.

### Added
- Tests for every command against a fixture module, run through the same
  code path as the CLI. Total coverage is now about 87%, from 53%.

## [0.1.0] — 2026-12-08

First release: `init`, `run`, `sync`, `render` and `version`.
