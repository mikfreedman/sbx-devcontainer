package transform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
	"github.com/mikfreedman/sbx-devcontainer/internal/kit"
)

// translate runs one devcontainer.json through the given transforms.
func translate(t *testing.T, src string, dir fstest.MapFS, apply map[string]Func) (kit.Descriptor, []Feature) {
	t.Helper()
	doc, err := jsonc.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	s := NewState(dir)
	ctx := s.Root(doc)
	for _, m := range ctx.Members(doc.Root, "property") {
		apply[m.Key](ctx, m)
	}
	d, features, warnings := s.Assemble()
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %+v", warnings)
	}
	return d, features
}

func lifecycleOf(t *testing.T, d kit.Descriptor) kit.Lifecycle {
	t.Helper()
	for _, c := range d.Capabilities {
		if lc, ok := c.Config.(kit.Lifecycle); ok {
			return lc
		}
	}
	t.Fatal("no lifecycle capability")
	return kit.Lifecycle{}
}

// runHook runs a hook's argv as a runtime would: with only the declared env
// plus the platform baseline.
func runHook(t *testing.T, h *kit.Hook, env map[string]string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), h.Command[0], h.Command[1:]...) //nolint:gosec // running generated hooks is the test
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	for _, name := range append([]string{"HOME", "OUT"}, h.Env...) {
		if v, ok := env[name]; ok {
			cmd.Env = append(cmd.Env, name+"="+v)
		}
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hook %q failed: %v\n%s", h.Description, err, out)
	}
}

func readOut(t *testing.T, path string) string {
	t.Helper()
	got, err := os.ReadFile(path) //nolint:gosec // a file the test wrote
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

// TestHooksRunInTheWorkspace runs the generated hooks under sh: a string
// command through the shell, an array verbatim, both in WORKSPACE_DIR, or
// in HOME when the runtime assigns no workspace.
func TestHooksRunInTheWorkspace(t *testing.T) {
	t.Parallel()
	src := `{
		"onCreateCommand": "pwd > \"$OUT\"; printf '%s' \"$GREETING\" >> \"$OUT\"",
		"postCreateCommand": ["sh", "-c", "pwd > \"$0\"; printf '<%s>' \"$@\" >> \"$0\"", "OUTFILE", "a b", "it's", "$HOME", "x\ny", ""],
		"containerEnv": {"GREETING": "hi 'there' $USER"}
	}`
	tests := []struct {
		name      string
		workspace bool
	}{
		{name: "with a workspace", workspace: true},
		{name: "without a workspace", workspace: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tmp := t.TempDir()
			home, ws := filepath.Join(tmp, "home"), filepath.Join(tmp, "ws")
			for _, d := range []string{home, ws} {
				if err := os.Mkdir(d, 0o750); err != nil {
					t.Fatal(err)
				}
			}
			out := filepath.Join(tmp, "out")
			d, _ := translate(t, strings.ReplaceAll(src, "OUTFILE", out+"2"), nil, map[string]Func{
				"onCreateCommand": OnCreateCommand, "postCreateCommand": PostCreateCommand, "containerEnv": ContainerEnv,
			})
			env := map[string]string{"HOME": home, "OUT": out, "GREETING": *d.Args["GREETING"].Default}
			want := home
			if tt.workspace {
				env["WORKSPACE_DIR"], want = ws, ws
			}
			lc := lifecycleOf(t, d)
			for i := range lc.Install {
				runHook(t, &lc.Install[i], env)
			}
			if got := readOut(t, out); got != want+"\nhi 'there' $USER" {
				t.Errorf("string command wrote %q", got)
			}
			if got := readOut(t, out+"2"); got != want+"\n<a b><it's><$HOME><x\ny><>" {
				t.Errorf("array command wrote %q", got)
			}
		})
	}
}

// TestFeatureWrapperPassesOptionsVerbatim stages a Feature as the frontend
// will and runs its install hook: install.sh must run from its own
// directory and see every option exactly as written.
func TestFeatureWrapperPassesOptionsVerbatim(t *testing.T) {
	t.Parallel()
	installSh := "#!/bin/sh\n{ pwd; printf '%s|' \"$VERSION\" \"$PROXY\" \"$FLAG\" \"$DEFAULTED\" \"$_REMOTE_USER\"; } > \"$OUT\"\n"
	dir := fstest.MapFS{
		"tool/devcontainer-feature.json": {Data: []byte(`{"id": "tool", "options": {
			"version": {"type": "string"}, "proxy": {"type": "string"}, "flag": {"type": "boolean", "default": true},
			"defaulted": {"type": "string", "default": "d$ 'x'"}}}`)},
		"tool/install.sh": {Data: []byte(installSh)},
	}
	src := `{"features": {"./tool": {"version": "1.2", "proxy": "it's \"$GOPROXY\" ${HOME} ` + "`id`" + `\nline two", "flag": false}}}`
	d, features := translate(t, src, dir, map[string]Func{"features": Features})
	if len(features) != 1 {
		t.Fatalf("staged %d Features, want 1", len(features))
	}

	// Stage the Feature where its hook expects it, rooted in a temp dir.
	root := t.TempDir()
	staged := filepath.Join(root, features[0].ID)
	if err := os.MkdirAll(staged, 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]File{"install.sh": {Name: "install.sh", Content: installSh, Mode: 0o644}}
	for _, f := range features[0].Files {
		files[f.Name] = f
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(staged, f.Name), []byte(f.Content), f.Mode); err != nil {
			t.Fatal(err)
		}
	}
	hook := lifecycleOf(t, d).Install[0]
	if hook.User != "0" {
		t.Errorf("Feature install hook runs as %q, want root", hook.User)
	}
	hook.Command = []string{hook.Command[0], strings.Replace(hook.Command[1], FeatureRoot, root, 1)}
	out := filepath.Join(root, "out")
	runHook(t, &hook, map[string]string{"HOME": root, "OUT": out})

	want := staged + "\n1.2|it's \"$GOPROXY\" ${HOME} `id`\nline two|false|d$ 'x'|agent|"
	if got := readOut(t, out); got != want {
		t.Errorf("install.sh saw\n%q\nwant\n%q", got, want)
	}
}
