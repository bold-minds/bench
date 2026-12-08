package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bold-minds/bench/internal/model"
)

// writeFile creates path's parent directories and writes content to it,
// failing the test on any error.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func setupTestRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	// Package with benchmarks
	pkgA := filepath.Join(root, "internal", "alpha")
	writeFile(t, filepath.Join(pkgA, "alpha.go"), "package alpha\n")
	writeFile(t, filepath.Join(pkgA, "alpha_test.go"), `package alpha

import "testing"

func BenchmarkAlpha(b *testing.B) {
	for i := 0; i < b.N; i++ {}
}
`)

	// Package without benchmarks
	pkgB := filepath.Join(root, "internal", "beta")
	writeFile(t, filepath.Join(pkgB, "beta.go"), "package beta\n")
	writeFile(t, filepath.Join(pkgB, "beta_test.go"), `package beta

import "testing"

func TestBeta(t *testing.T) {}
`)

	// Nested package with benchmarks
	pkgC := filepath.Join(root, "internal", "gamma", "deep")
	writeFile(t, filepath.Join(pkgC, "deep.go"), "package deep\n")
	writeFile(t, filepath.Join(pkgC, "bench_test.go"), `package deep

import "testing"

func BenchmarkDeep(b *testing.B) {
	for i := 0; i < b.N; i++ {}
}
`)

	return root
}

func TestFindPackages_All(t *testing.T) {
	root := setupTestRepo(t)

	pkgs, err := FindPackages(root, model.Target{Kind: model.TargetAll})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 2 {
		t.Fatalf("expected 2 packages with benchmarks, got %d: %v", len(pkgs), pkgs)
	}

	// Should find alpha and gamma/deep, but not beta
	found := map[string]bool{}
	for _, p := range pkgs {
		found[p] = true
	}
	if !found[filepath.Join("internal", "alpha")] {
		t.Error("expected to find internal/alpha")
	}
	if !found[filepath.Join("internal", "gamma", "deep")] {
		t.Error("expected to find internal/gamma/deep")
	}
	if found[filepath.Join("internal", "beta")] {
		t.Error("should not find internal/beta (no benchmarks)")
	}
}

func TestFindPackages_SpecificPackage(t *testing.T) {
	root := setupTestRepo(t)

	pkgs, err := FindPackages(root, model.Target{
		Kind:  model.TargetPackage,
		Value: filepath.Join("internal", "alpha"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("expected 1 package, got %d", len(pkgs))
	}
}

func TestFindPackages_SpecificPackage_NoBenchmarks(t *testing.T) {
	root := setupTestRepo(t)

	_, err := FindPackages(root, model.Target{
		Kind:  model.TargetPackage,
		Value: filepath.Join("internal", "beta"),
	})
	if err == nil {
		t.Fatal("expected error for package without benchmarks")
	}
}

func TestFindPackages_BenchmarkName(t *testing.T) {
	root := setupTestRepo(t)

	pkgs, err := FindPackages(root, model.Target{
		Kind:  model.TargetBenchmark,
		Value: "BenchmarkDeep",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("expected 1 package, got %d", len(pkgs))
	}
	if pkgs[0] != filepath.Join("internal", "gamma", "deep") {
		t.Errorf("expected internal/gamma/deep, got %q", pkgs[0])
	}
}

func TestFindPackages_BenchmarkName_NotFound(t *testing.T) {
	root := setupTestRepo(t)

	_, err := FindPackages(root, model.Target{
		Kind:  model.TargetBenchmark,
		Value: "BenchmarkNonexistent",
	})
	if err == nil {
		t.Fatal("expected error for nonexistent benchmark")
	}
}

func TestFindPackages_Recursive(t *testing.T) {
	root := setupTestRepo(t)

	pkgs, err := FindPackages(root, model.Target{
		Kind:  model.TargetRecursive,
		Value: "internal/gamma/...",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("expected 1 package under gamma, got %d: %v", len(pkgs), pkgs)
	}
}

func TestFindPackages_SkipsHiddenAndVendor(t *testing.T) {
	root := setupTestRepo(t)

	// Create a hidden dir and vendor dir with benchmarks
	for _, name := range []string{".hidden", "vendor"} {
		writeFile(t, filepath.Join(root, name, "bench_test.go"), `package x
import "testing"
func BenchmarkHidden(b *testing.B) {}
`)
	}

	pkgs, err := FindPackages(root, model.Target{Kind: model.TargetAll})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, p := range pkgs {
		if p == ".hidden" || p == "vendor" {
			t.Errorf("should not find package in %s", p)
		}
	}
}
