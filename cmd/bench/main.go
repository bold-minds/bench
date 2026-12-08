// Command bench keeps per-package benchmark history in git and renders it
// as markdown. Run "bench --help" for the commands, or see the README.
package main

import (
	"os"

	"github.com/bold-minds/bench/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
