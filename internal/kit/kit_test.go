package kit

import (
	"bytes"
	"strings"
	"testing"

	"github.com/docker/sandbox-kit-spec/v3/spec"
)

// lines joins expected output lines, each ending in a newline.
func lines(ls ...string) string { return strings.Join(ls, "\n") + "\n" }

func TestRender(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		desc Descriptor
		want string
	}{
		{
			name: "empty mixin",
			want: "schemaVersion: \"3\"\nkind: mixin\n",
		},
		{
			name: "display name",
			desc: Descriptor{DisplayName: "Go: 1.27"},
			want: "schemaVersion: \"3\"\ndisplayName: 'Go: 1.27'\nkind: mixin\n",
		},
		{
			name: "args sorted by name",
			desc: Descriptor{Args: map[string]Arg{
				"ZED":   {Default: new("z"), Env: "ZED"},
				"ALPHA": {Default: new(""), Env: "ALPHA"},
			}},
			want: lines(
				`schemaVersion: "3"`,
				`kind: mixin`,
				`args:`,
				`  ALPHA:`,
				`    default: ""`,
				`    env: ALPHA`,
				`  ZED:`,
				`    default: z`,
				`    env: ZED`,
			),
		},
		{
			name: "capabilities keep their order",
			desc: Descriptor{Capabilities: []Capability{
				{Type: "com.docker.sandbox/privileged@1"},
				{Type: "com.docker.sandbox/port@1", Config: map[string]any{"name": "web", "container": 8080}},
			}},
			want: lines(
				`schemaVersion: "3"`,
				`kind: mixin`,
				`capabilities:`,
				`  - type: com.docker.sandbox/privileged@1`,
				`  - type: com.docker.sandbox/port@1`,
				`    config:`,
				`      container: 8080`,
				`      name: web`,
			),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.desc.Render()
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("Render() =\n%s\nwant\n%s", got, tt.want)
			}
			validate(t, got)
		})
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	t.Parallel()
	d := Descriptor{Args: map[string]Arg{}}
	for _, name := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
		d.Args[name] = Arg{Default: new(name), Env: name}
	}
	first, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}
	for range 20 {
		again, err := d.Render()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(again, first) {
			t.Fatalf("Render() changed between runs:\n%s\nthen\n%s", first, again)
		}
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
