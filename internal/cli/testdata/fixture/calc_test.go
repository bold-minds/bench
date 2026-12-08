package calc

import "testing"

var sink []int

func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Add(i, 1)
	}
}

func BenchmarkSquares(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = Squares(64)
	}
}
