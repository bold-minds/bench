// Package strs is a nested fixture package for the bench CLI tests.
package strs

import "strings"

// Join joins parts with a comma.
func Join(parts []string) string { return strings.Join(parts, ",") }
