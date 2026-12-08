// Package calc is a fixture module for the bench CLI tests. The tests copy
// this directory to a temporary directory and add a go.mod there; it has no
// go.mod of its own so that it ships inside the bench module.
package calc

// Add returns a + b.
func Add(a, b int) int { return a + b }

// Squares returns the squares of 0..n-1 in a new slice.
func Squares(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i * i
	}
	return out
}
