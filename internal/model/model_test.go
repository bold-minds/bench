package model

import (
	"reflect"
	"testing"
)

// The README documents these defaults; this test keeps the two in step.
func TestDefaultConfig(t *testing.T) {
	got := DefaultConfig()
	want := Config{
		BenchmarkFlags: []string{"-benchmem", "-count=1"},
		DateFormat:     "2006-01-02",
		OutputFormat:   "table",
		HistoryCap:     20,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultConfig() = %+v, want %+v", got, want)
	}

	// Each call returns its own flag slice, so a caller that appends to
	// it cannot change the defaults another caller sees.
	got.BenchmarkFlags[0] = "changed"
	if DefaultConfig().BenchmarkFlags[0] != "-benchmem" {
		t.Error("DefaultConfig shares its BenchmarkFlags slice between calls")
	}
}
