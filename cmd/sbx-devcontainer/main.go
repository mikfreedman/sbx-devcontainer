// Command sbx-devcontainer is the debug CLI for the devcontainer.json to
// Kit translation. It only reports its version until the translation exists.
package main

import (
	"fmt"
	"os"

	"github.com/mikfreedman/sbx-devcontainer/internal/version"
)

func main() {
	if _, err := fmt.Fprintln(os.Stdout, "sbx-devcontainer", version.String()); err != nil {
		os.Exit(1)
	}
}
