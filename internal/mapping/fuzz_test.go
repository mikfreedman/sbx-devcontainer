package mapping

import (
	"io/fs"
	"os"
	"slices"
	"testing"

	"github.com/docker/sandbox-kit-spec/v3/spec"

	"github.com/mikfreedman/sbx-devcontainer/internal/kit"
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
	// The kitchen-sink directory holds a local Feature, so inputs naming
	// "./linters" reach Feature loading.
	dir := os.DirFS(goldenDir + "/kitchen-sink")
	f.Fuzz(func(t *testing.T, src []byte) {
		res, err := Translate(src, dir)
		if err != nil {
			return
		}
		out, err := res.Descriptor.Render()
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		validate(t, out)
		roundTrip(t, res, out)
	})
}

// roundTrip checks that upstream decodes the rendered descriptor to the
// values translated: validating is not enough if a value changed on the way.
func roundTrip(t *testing.T, res *Result, out []byte) {
	t.Helper()
	d, err := spec.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	if d.DisplayName != res.Descriptor.DisplayName {
		t.Fatalf("displayName %q decoded as %q", res.Descriptor.DisplayName, d.DisplayName)
	}
	for name, arg := range res.Descriptor.Args {
		got := d.Args[name].Default
		if got == nil || *got != *arg.Default {
			t.Fatalf("arg %s default %q decoded as %v", name, *arg.Default, got)
		}
	}
	for _, c := range d.Capabilities {
		if c.Type != kit.TypeLifecycle {
			continue
		}
		var lc spec.Lifecycle
		if err := spec.DecodeCapabilityConfig(c, &lc); err != nil {
			t.Fatal(err)
		}
		got := make([][]string, 0, len(lc.Install)+len(lc.Startup))
		for _, h := range lc.Install {
			got = append(got, h.Command)
		}
		for _, h := range lc.Startup {
			got = append(got, h.Command)
		}
		want := lifecycleOf(res.Descriptor)
		hooks := slices.Concat(want.Install, want.Startup)
		if len(got) != len(hooks) {
			t.Fatalf("%d hooks decoded as %d", len(hooks), len(got))
		}
		for i, h := range hooks {
			if !slices.Equal(got[i], h.Command) {
				t.Fatalf("hook %d command %q decoded as %q", i, h.Command, got[i])
			}
		}
	}
}

func lifecycleOf(d kit.Descriptor) kit.Lifecycle {
	for _, c := range d.Capabilities {
		if lc, ok := c.Config.(kit.Lifecycle); ok {
			return lc
		}
	}
	return kit.Lifecycle{}
}
