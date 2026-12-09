package mapping

import (
	"io/fs"
	"os"
	"testing"
)

// FuzzTranslate checks that whatever translates also renders to a
// descriptor the upstream Kit decoder accepts.
func FuzzTranslate(f *testing.F) {
	golden := os.DirFS(goldenDir)
	seeds, err := fs.Glob(golden, "*/devcontainer.json")
	if err != nil {
		f.Fatal(err)
	}
	for _, name := range seeds {
		src, err := fs.ReadFile(golden, name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		res, err := Translate(src)
		if err != nil {
			return
		}
		out, err := res.Descriptor.Render()
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		validate(t, out)
	})
}
