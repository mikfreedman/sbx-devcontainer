// Command sbx-devcontainer is the debug CLI for the devcontainer.json to Kit
// translation. It runs the same translation as the BuildKit frontend,
// without BuildKit, and prints the descriptor and the warnings.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mikfreedman/sbx-devcontainer/internal/mapping"
	"github.com/mikfreedman/sbx-devcontainer/internal/version"
)

const usage = "usage:\n" +
	"  sbx-devcontainer translate <devcontainer.json>\n" +
	"      Print the generated Kit descriptor on stdout and warnings on stderr.\n" +
	"  sbx-devcontainer support-matrix\n" +
	"      Print docs/SUPPORT.md.\n" +
	"  sbx-devcontainer version\n"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "")
	}
	switch cmd, rest := args[0], args[1:]; {
	case cmd == "translate" && len(rest) == 1:
		return translate(rest[0], stdout, stderr)
	case cmd == "support-matrix" && len(rest) == 0:
		return report(stderr, mapping.WriteSupportMatrix(stdout))
	case cmd == "version" && len(rest) == 0:
		_, err := fmt.Fprintln(stdout, "sbx-devcontainer", version.String())
		return report(stderr, err)
	case cmd == "help" || cmd == "-h" || cmd == "--help":
		_, err := fmt.Fprint(stdout, usage)
		return report(stderr, err)
	case cmd == "translate" || cmd == "support-matrix" || cmd == "version":
		return usageError(stderr, "")
	default:
		return usageError(stderr, fmt.Sprintf("sbx-devcontainer: unknown command %q\n", cmd))
	}
}

func translate(path string, stdout, stderr io.Writer) int {
	src, err := os.ReadFile(path) //nolint:gosec // reading the file the user names is the point
	if err != nil {
		return report(stderr, err)
	}
	res, err := mapping.Translate(src, os.DirFS(filepath.Dir(path)))
	if err != nil {
		return report(stderr, fmt.Errorf("%s: %w", path, err))
	}
	for _, w := range res.Warnings {
		file := path
		if w.File != "" {
			file = filepath.Join(filepath.Dir(path), filepath.FromSlash(w.File))
		}
		if _, werr := fmt.Fprintf(stderr, "%s:%d:%d: warning: %s\n", file, w.Start.Line, w.Start.Column, w.Message); werr != nil {
			return 1
		}
	}
	out, err := res.Descriptor.Render()
	if err == nil {
		_, err = stdout.Write(out)
	}
	return report(stderr, err)
}

// report prints err, if any, and returns the exit code for it.
func report(stderr io.Writer, err error) int {
	if err == nil {
		return 0
	}
	// Nothing is left to report a failure to write stderr to; the exit
	// code still says it failed.
	_, _ = fmt.Fprintln(stderr, "sbx-devcontainer:", err) //nolint:errcheck // see above
	return 1
}

// usageError prints msg and the usage text and returns the usage exit code.
func usageError(stderr io.Writer, msg string) int {
	if _, err := io.WriteString(stderr, msg+usage); err != nil {
		return 1
	}
	return 2
}
