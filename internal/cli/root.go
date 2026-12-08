// Package cli implements the bench command-line interface.
package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// version can be set at link time:
//
//	go build -ldflags "-X github.com/bold-minds/bench/internal/cli.version=v1.2.3"
//
// When it is empty, the module version recorded in the binary's build
// info is used; `go install github.com/bold-minds/bench/cmd/bench@v0.1.1`
// records v0.1.1.
var version = ""

// opts holds all flag values and I/O, scoped to a single command execution.
type opts struct {
	config    string
	verbose   bool
	dryRun    bool
	recursive bool
	output    string
	template  string

	// dir is the repository root the commands work in; empty means the
	// process working directory.
	dir    string
	stdout io.Writer
	stderr io.Writer
}

// workDir returns the directory the commands operate on.
func (o *opts) workDir() (string, error) {
	if o.dir != "" {
		return o.dir, nil
	}
	return os.Getwd()
}

// resolvePath makes a relative path from a flag or config file relative
// to root, the directory bench works in. Empty and absolute paths are
// returned unchanged.
func resolvePath(root, p string) string {
	if p == "" || filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}

func newRootCmd(o *opts) *cobra.Command {
	root := &cobra.Command{
		Use:   "bench",
		Short: "Manage Go benchmark results",
		Long:  "bench runs Go benchmarks, keeps per-package history in .benchmarks.yaml, and renders it as markdown.",
		// On failure print only "Error: ..." (cobra writes it to stderr),
		// not the full usage text.
		SilenceUsage: true,
	}
	root.SetOut(o.stdout)
	root.SetErr(o.stderr)

	root.PersistentFlags().StringVarP(&o.config, "config", "c", "", "custom config file")
	root.PersistentFlags().BoolVarP(&o.verbose, "verbose", "v", false, "verbose output")
	root.PersistentFlags().BoolVar(&o.dryRun, "dry-run", false, "show what would be done without executing")
	root.PersistentFlags().BoolVarP(&o.recursive, "recursive", "r", false, "include subdirectories")

	root.AddCommand(newRunCmd(o))
	root.AddCommand(newSyncCmd(o))
	root.AddCommand(newRenderCmd(o))
	root.AddCommand(newInitCmd(o))
	root.AddCommand(newVersionCmd(o))

	return root
}

func newVersionCmd(o *opts) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(o.stdout, "bench %s\n", resolveVersion(version, debug.ReadBuildInfo))
			return err
		},
	}
}

// resolveVersion returns the link-time version if set, else the main
// module's version from the build info, else "dev". A binary built from a
// local checkout without version control info reports "(devel)", which is
// treated as unset.
func resolveVersion(linked string, readBuildInfo func() (*debug.BuildInfo, bool)) string {
	if linked != "" {
		return linked
	}
	if info, ok := readBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// run executes bench with args in dir, writing to stdout and stderr.
// It returns the process exit code: 0 on success, 1 on error.
func run(args []string, dir string, stdout, stderr io.Writer) int {
	o := &opts{dir: dir, stdout: stdout, stderr: stderr}
	cmd := newRootCmd(o)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		return 1
	}
	return 0
}

// Execute runs bench with the process arguments in the working directory.
// It returns 0 on success, 1 on error.
func Execute() int {
	return run(os.Args[1:], "", os.Stdout, os.Stderr)
}
