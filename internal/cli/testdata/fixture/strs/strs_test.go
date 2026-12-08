package strs

import "testing"

var sink string

func BenchmarkJoin(b *testing.B) {
	parts := []string{"a", "b", "c"}
	for i := 0; i < b.N; i++ {
		sink = Join(parts)
	}
}
