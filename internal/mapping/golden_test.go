package mapping

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/docker/sandbox-kit-spec/v3/spec"
)

var update = flag.Bool("update", false, "rewrite golden files")

const goldenDir = "../../testdata/golden"

// TestGolden translates testdata/golden/<case>/devcontainer.json and compares
// the descriptor and warnings with the expected files beside it. Run with
// -update to rewrite them.
func TestGolden(t *testing.T) {
	t.Parallel()
	root, err := os.OpenRoot(goldenDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	cases, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no golden cases")
	}
	for _, c := range cases {
		dir := c.Name()
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			src, err := root.ReadFile(path.Join(dir, "devcontainer.json"))
			if err != nil {
				t.Fatal(err)
			}
			res, err := Translate(src)
			if err != nil {
				t.Fatal(err)
			}
			descriptor, err := res.Descriptor.Render()
			if err != nil {
				t.Fatal(err)
			}
			validate(t, descriptor)
			compareGolden(t, root, path.Join(dir, "expected.kit.yaml"), descriptor)
			compareGolden(t, root, path.Join(dir, "expected.warnings.txt"), []byte(formatWarnings(res.Warnings)))
		})
	}
}

func formatWarnings(ws []Warning) string {
	var b strings.Builder
	for _, w := range ws {
		fmt.Fprintf(&b, "%d:%d: %s\n", w.Start.Line, w.Start.Column, w.Message)
	}
	return b.String()
}

func compareGolden(t *testing.T, root *os.Root, name string, got []byte) {
	t.Helper()
	if *update {
		if err := root.WriteFile(name, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := root.ReadFile(name)
	if err != nil {
		t.Fatalf("%v (run the test with -update to create it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs (run with -update to accept):\ngot:\n%s\nwant:\n%s", name, got, want)
	}
}

// validate checks a rendered descriptor with the upstream Kit decoder, the
// same check the stock frontend applies.
func validate(t *testing.T, raw []byte) {
	t.Helper()
	d, err := spec.Decode(raw)
	if err != nil {
		t.Fatalf("spec.Decode: %v\n%s", err, raw)
	}
	if _, err := spec.ValidateDeclarations(raw, d); err != nil {
		t.Fatalf("spec.ValidateDeclarations: %v\n%s", err, raw)
	}
}
