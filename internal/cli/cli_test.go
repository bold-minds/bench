package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"
	"testing"

	"github.com/bold-minds/bench/internal/datafile"
	"github.com/bold-minds/bench/internal/model"
)

// TestMain points the home directory at an empty temporary directory so
// a ~/.bench.yaml on the machine running the tests cannot change their
// results. The Go build and module caches are pinned to their current
// locations first, so the `go test` runs the CLI starts stay warm.
func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	out, err := exec.Command("go", "env", "GOCACHE", "GOMODCACHE", "GOPATH").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "go env:", err)
		return 1
	}
	vals := strings.Split(strings.TrimSpace(string(out)), "\n")
	for i, key := range []string{"GOCACHE", "GOMODCACHE", "GOPATH"} {
		if i < len(vals) {
			if err = os.Setenv(key, strings.TrimSpace(vals[i])); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
	}

	home, err := os.MkdirTemp("", "bench-cli-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(home) }()
	for _, key := range []string{"HOME", "USERPROFILE"} {
		if err = os.Setenv(key, home); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}

	return m.Run()
}

// fixture copies testdata/fixture into a new temporary directory, adds a
// go.mod for module example.com/fixture, and returns the directory.
func fixture(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	src := filepath.Join("testdata", "fixture")
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(src, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		data, readErr := os.ReadFile(path) //nolint:gosec // path comes from walking testdata
		if readErr != nil {
			return readErr
		}
		return os.WriteFile(target, data, 0o600) //nolint:gosec // target is under t.TempDir()
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dst, "go.mod"), "module example.com/fixture\n\ngo 1.22\n")
	return dst
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// bench runs the CLI with args in dir and returns its output and exit code.
func bench(dir string, args ...string) (stdout, stderr string, code int) {
	var out, errOut bytes.Buffer
	code = run(args, dir, &out, &errOut)
	return out.String(), errOut.String(), code
}

// writeData stores a .benchmarks.yaml with two dated entries for
// BenchmarkAdd in dir, so render can be tested without running benchmarks.
func writeData(t *testing.T, dir string) {
	t.Helper()
	pf := &model.PackageFile{
		Package:     "example.com/fixture",
		LastUpdated: "2026-12-08",
		Benchmarks: map[string][]model.HistoryEntry{
			"BenchmarkAdd-8": {
				{Date: "2026-12-01", NsOp: 2.0, BOp: 0, AllocsOp: 0},
				{Date: "2026-12-08", NsOp: 1.5, BOp: 0, AllocsOp: 0},
			},
		},
	}
	if err := datafile.Write(dir, pf); err != nil {
		t.Fatal(err)
	}
}

func TestInit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		existing   bool
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
		wantFile   bool
	}{
		{name: "creates config", args: []string{"init"}, wantStdout: "Created .bench.yaml\n", wantFile: true},
		{name: "dry run writes nothing", args: []string{"init", "--dry-run"}, wantStdout: "Would create .bench.yaml\n"},
		{name: "refuses to overwrite", existing: true, args: []string{"init"}, wantCode: 1, wantStderr: ".bench.yaml already exists", wantFile: true},
		{name: "takes no arguments", args: []string{"init", "extra"}, wantCode: 1, wantStderr: "unknown command"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			cfgPath := filepath.Join(dir, ".bench.yaml")
			if tt.existing {
				writeFile(t, cfgPath, "history_cap: 5\n")
			}

			stdout, stderr, code := bench(dir, tt.args...)

			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d; stderr: %s", code, tt.wantCode, stderr)
			}
			if tt.wantStdout != "" && stdout != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout, tt.wantStdout)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.wantStderr)
			}
			if got := fileExists(cfgPath); got != tt.wantFile {
				t.Fatalf(".bench.yaml exists = %v, want %v", got, tt.wantFile)
			}
			if tt.existing {
				if got := readFile(t, cfgPath); got != "history_cap: 5\n" {
					t.Errorf("existing .bench.yaml was changed to %q", got)
				}
			} else if tt.wantFile {
				if got := readFile(t, cfgPath); got != defaultConfigContent {
					t.Errorf(".bench.yaml content = %q, want the default config", got)
				}
			}
		})
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		wantCode int
		check    func(t *testing.T, stdout, stderr string)
	}{
		{
			name: "table for every package with benchmarks",
			args: []string{"run", "all"},
			check: func(t *testing.T, stdout, _ string) {
				for _, want := range []string{"example.com/fixture\n", "example.com/fixture/strs\n", "ns/op", "allocs/op", "BenchmarkAdd", "BenchmarkSquares", "BenchmarkJoin"} {
					if !strings.Contains(stdout, want) {
						t.Errorf("table output missing %q:\n%s", want, stdout)
					}
				}
				if strings.Contains(stdout, "nobench") {
					t.Errorf("package without benchmarks was run:\n%s", stdout)
				}
			},
		},
		{
			name: "json",
			args: []string{"run", "--output", "json"},
			check: func(t *testing.T, stdout, _ string) {
				var got []model.PackageResults
				if err := json.Unmarshal([]byte(stdout), &got); err != nil {
					t.Fatalf("output is not JSON: %v\n%s", err, stdout)
				}
				names := map[string][]string{}
				for _, p := range got {
					for _, r := range p.Results {
						names[p.PackagePath] = append(names[p.PackagePath], benchBase(r.Name))
					}
				}
				if fmt.Sprint(names["example.com/fixture"]) != "[BenchmarkAdd BenchmarkSquares]" {
					t.Errorf("root package benchmarks = %v", names["example.com/fixture"])
				}
				if fmt.Sprint(names["example.com/fixture/strs"]) != "[BenchmarkJoin]" {
					t.Errorf("strs benchmarks = %v", names["example.com/fixture/strs"])
				}
			},
		},
		{
			name: "raw go test output",
			args: []string{"run", "-o", "raw"},
			check: func(t *testing.T, stdout, _ string) {
				if !strings.Contains(stdout, "pkg: example.com/fixture") || !strings.Contains(stdout, " ns/op") {
					t.Errorf("raw output is not go test output:\n%s", stdout)
				}
			},
		},
		{
			name: "single benchmark by name",
			args: []string{"run", "BenchmarkJoin", "-o", "json"},
			check: func(t *testing.T, stdout, _ string) {
				var got []model.PackageResults
				if err := json.Unmarshal([]byte(stdout), &got); err != nil {
					t.Fatalf("output is not JSON: %v\n%s", err, stdout)
				}
				if len(got) != 1 || len(got[0].Results) != 1 || benchBase(got[0].Results[0].Name) != "BenchmarkJoin" {
					t.Errorf("want only BenchmarkJoin, got %+v", got)
				}
			},
		},
		{
			name: "dry run lists packages and runs nothing",
			args: []string{"run", "./...", "--dry-run", "--verbose"},
			check: func(t *testing.T, stdout, stderr string) {
				if stdout != "Would run benchmarks in:\n  ./.\n  ./strs\n" {
					t.Errorf("stdout = %q", stdout)
				}
				if !strings.Contains(stderr, "Found 2 package(s) with benchmarks") {
					t.Errorf("stderr = %q", stderr)
				}
			},
		},
		{
			name:     "package without benchmarks",
			args:     []string{"run", "nobench"},
			wantCode: 1,
			check: func(t *testing.T, _, stderr string) {
				if !strings.Contains(stderr, "no benchmark tests found in nobench") {
					t.Errorf("stderr = %q", stderr)
				}
			},
		},
		{
			name:     "missing --config file",
			args:     []string{"run", "--config", "missing.yaml"},
			wantCode: 1,
			check: func(t *testing.T, _, stderr string) {
				if !strings.Contains(stderr, "loading config") {
					t.Errorf("stderr = %q", stderr)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := fixture(t)

			stdout, stderr, code := bench(dir, tt.args...)

			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d; stderr: %s", code, tt.wantCode, stderr)
			}
			tt.check(t, stdout, stderr)
			for _, f := range []string{datafile.FileName, "benchmarks.md"} {
				if fileExists(filepath.Join(dir, f)) {
					t.Errorf("run wrote %s; it must not write files", f)
				}
			}
		})
	}
}

func TestSync(t *testing.T) {
	t.Parallel()

	t.Run("writes history and markdown per package", func(t *testing.T) {
		t.Parallel()
		dir := fixture(t)

		stdout, stderr, code := bench(dir, "sync", "all")
		if code != 0 {
			t.Fatalf("exit code = %d; stderr: %s", code, stderr)
		}
		if stdout != "synced . (2 benchmarks)\nsynced strs (1 benchmarks)\n" {
			t.Errorf("stdout = %q", stdout)
		}

		for pkg, want := range map[string][]string{
			".":    {"BenchmarkAdd", "BenchmarkSquares"},
			"strs": {"BenchmarkJoin"},
		} {
			pf, err := datafile.Read(filepath.Join(dir, pkg))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for name, history := range pf.Benchmarks {
				if len(history) != 1 {
					t.Errorf("%s %s: %d history entries, want 1", pkg, name, len(history))
				}
				got = append(got, benchBase(name))
			}
			if fmt.Sprint(sorted(got)) != fmt.Sprint(want) {
				t.Errorf("%s: benchmarks = %v, want %v", pkg, got, want)
			}
			if pf.LastUpdated == "" {
				t.Errorf("%s: last_updated not set", pkg)
			}
			md := readFile(t, filepath.Join(dir, pkg, "benchmarks.md"))
			if !strings.Contains(md, "# "+pf.Package+" Benchmarks") {
				t.Errorf("%s/benchmarks.md has no title for %s:\n%s", pkg, pf.Package, md)
			}
		}
		if fileExists(filepath.Join(dir, "nobench", datafile.FileName)) {
			t.Error("sync wrote data for a package without benchmarks")
		}
	})

	t.Run("one package with its configured template", func(t *testing.T) {
		t.Parallel()
		dir := fixture(t)
		writeFile(t, filepath.Join(dir, "short.md.tmpl"), "{{ range .Latest }}{{ .Name }}\n{{ end }}")
		writeFile(t, filepath.Join(dir, "sync.yaml"), "benchmark_flags: [-benchmem, -count=1, -benchtime=1x]\npackages:\n  strs:\n    template: short.md.tmpl\n")

		_, stderr, code := bench(dir, "sync", "strs", "--config", "sync.yaml")
		if code != 0 {
			t.Fatalf("exit code = %d; stderr: %s", code, stderr)
		}
		md := readFile(t, filepath.Join(dir, "strs", "benchmarks.md"))
		if !regexp.MustCompile(`^BenchmarkJoin(-\d+)?\n$`).MatchString(md) {
			t.Errorf("benchmarks.md = %q, want the custom template's output", md)
		}
		if fileExists(filepath.Join(dir, datafile.FileName)) {
			t.Error("sync of strs wrote data for the root package")
		}
	})

	t.Run("dry run writes nothing", func(t *testing.T) {
		t.Parallel()
		dir := fixture(t)

		stdout, stderr, code := bench(dir, "sync", "--dry-run")
		if code != 0 {
			t.Fatalf("exit code = %d; stderr: %s", code, stderr)
		}
		if stdout != "Would sync benchmarks in:\n  ./.\n  ./strs\n" {
			t.Errorf("stdout = %q", stdout)
		}
		if fileExists(filepath.Join(dir, datafile.FileName)) {
			t.Error("dry run wrote data")
		}
	})
}

func TestRender(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		args       []string
		withData   bool
		wantCode   int
		wantStdout string
		wantStderr string
		wantMD     string // substring of the root package's benchmarks.md; "" = no file
	}{
		{
			name:       "default template",
			args:       []string{"render", "."},
			withData:   true,
			wantStdout: "rendered ./benchmarks.md\n",
			wantMD:     "| 2026-12-08 | 1.50 | 0 | 0 | -25.0% |",
		},
		{
			name:       "--template overrides",
			args:       []string{"render", ".", "--template", "custom.md.tmpl"},
			withData:   true,
			wantStdout: "rendered ./benchmarks.md\n",
			wantMD:     "custom: example.com/fixture",
		},
		{
			name:       "packages without data are skipped",
			args:       []string{"render", "all", "-v"},
			wantStderr: "skipping . (no benchmark data)",
		},
		{
			name:       "dry run",
			args:       []string{"render", "--dry-run"},
			withData:   true,
			wantStdout: "Would render markdown for:\n  ./.\n  ./strs\n",
		},
		{
			name:       "template that does not parse",
			args:       []string{"render", ".", "-t", "broken.md.tmpl"},
			withData:   true,
			wantCode:   1,
			wantStderr: "rendering markdown for .",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := fixture(t)
			writeFile(t, filepath.Join(dir, "custom.md.tmpl"), "custom: {{ .Package }}\n")
			writeFile(t, filepath.Join(dir, "broken.md.tmpl"), "{{ .Package \n")
			if tt.withData {
				writeData(t, dir)
			}

			stdout, stderr, code := bench(dir, tt.args...)

			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d; stderr: %s", code, tt.wantCode, stderr)
			}
			if tt.wantStdout != "" && stdout != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout, tt.wantStdout)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.wantStderr)
			}
			mdPath := filepath.Join(dir, "benchmarks.md")
			if tt.wantMD == "" {
				if fileExists(mdPath) {
					t.Errorf("benchmarks.md was written")
				}
				return
			}
			if md := readFile(t, mdPath); !strings.Contains(md, tt.wantMD) {
				t.Errorf("benchmarks.md does not contain %q:\n%s", tt.wantMD, md)
			}
		})
	}
}

func TestVersionCommand(t *testing.T) {
	t.Parallel()

	stdout, stderr, code := bench(t.TempDir(), "version")
	if code != 0 {
		t.Fatalf("exit code = %d; stderr: %s", code, stderr)
	}
	if !regexp.MustCompile(`^bench \S+\n$`).MatchString(stdout) {
		t.Errorf("stdout = %q, want \"bench <version>\"", stdout)
	}
}

func TestResolveVersion(t *testing.T) {
	t.Parallel()

	buildInfo := func(v string, ok bool) func() (*debug.BuildInfo, bool) {
		return func() (*debug.BuildInfo, bool) {
			if !ok {
				return nil, false
			}
			return &debug.BuildInfo{Main: debug.Module{Path: "github.com/bold-minds/bench", Version: v}}, true
		}
	}

	tests := []struct {
		name   string
		linked string
		read   func() (*debug.BuildInfo, bool)
		want   string
	}{
		{"go install @version", "", buildInfo("v0.1.1", true), "v0.1.1"},
		{"link-time version wins", "v9.9.9", buildInfo("v0.1.1", true), "v9.9.9"},
		{"local build without VCS info", "", buildInfo("(devel)", true), "dev"},
		{"empty module version", "", buildInfo("", true), "dev"},
		{"no build info", "", buildInfo("", false), "dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveVersion(tt.linked, tt.read); got != tt.want {
				t.Errorf("resolveVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnknownCommand(t *testing.T) {
	t.Parallel()

	_, stderr, code := bench(t.TempDir(), "nope")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, `unknown command "nope"`) {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestFindPkgDir(t *testing.T) {
	t.Parallel()

	pkgs := []string{".", "strs", filepath.Join("internal", "deep")}
	tests := []struct {
		name    string
		modPath string
		full    string
		want    string
	}{
		{"module root", "example.com/m", "example.com/m", "."},
		{"subpackage", "example.com/m", "example.com/m/strs", "strs"},
		{"nested subpackage", "example.com/m", "example.com/m/internal/deep", filepath.Join("internal", "deep")},
		{"no go.mod: suffix match", "", "example.com/m/internal/deep", filepath.Join("internal", "deep")},
		{"unknown package", "example.com/m", "example.com/m/other", ""},
		{"prefix is not a path boundary", "example.com/m", "example.com/mstrs", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := findPkgDir(tt.modPath, pkgs, tt.full); got != tt.want {
				t.Errorf("findPkgDir(%q, %q) = %q, want %q", tt.modPath, tt.full, got, tt.want)
			}
		})
	}
}

// benchBase strips the -GOMAXPROCS suffix go test adds to benchmark names.
func benchBase(name string) string {
	if i := strings.LastIndex(name, "-"); i > 0 {
		return name[:i]
	}
	return name
}

func sorted(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}
