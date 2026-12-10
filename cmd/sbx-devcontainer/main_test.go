package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	valid := write("devcontainer.json", "{\n  \"image\": \"debian\"\n}\n")
	broken := write("broken.json", "{")
	if err := os.Mkdir(filepath.Join(dir, "feat"), 0o750); err != nil {
		t.Fatal(err)
	}
	write("feat/devcontainer-feature.json", "{\n  \"id\": \"feat\",\n  \"capAdd\": []\n}\n")
	write("feat/install.sh", "#!/bin/sh\n")
	withFeature := write("with-feature.json", `{"features": {"./feat": {}}}`)

	tests := []struct {
		name       string
		args       []string
		code       int
		stdout     string
		stderr     string
		stdoutPart string
	}{
		{name: "no arguments", code: 2, stderr: usage},
		{name: "unknown command", args: []string{"frob"}, code: 2, stderr: "sbx-devcontainer: unknown command \"frob\"\n" + usage},
		{name: "help", args: []string{"help"}, stdout: usage},
		{name: "version", args: []string{"version"}, stdout: "sbx-devcontainer dev\n"},
		{
			name:   "translate",
			args:   []string{"translate", valid},
			stdout: "schemaVersion: \"3\"\ndisplayName: Dev Container\nkind: mixin\n",
			stderr: valid + ":2:3: warning: devcontainer property \"image\" is not supported yet and was ignored\n",
		},
		{
			name:       "translate with a Feature warning",
			args:       []string{"translate", withFeature},
			stdoutPart: "Install Feature",
			stderr:     filepath.Join(dir, "feat", "devcontainer-feature.json") + ":3:3: warning: Feature property \"capAdd\" has no Kit equivalent and was ignored\n",
		},
		{name: "translate without a file", args: []string{"translate"}, code: 2, stderr: usage},
		{name: "translate a missing file", args: []string{"translate", filepath.Join(dir, "nope.json")}, code: 1, stderr: "no such file"},
		{name: "translate malformed input", args: []string{"translate", broken}, code: 1, stderr: broken + ": parse devcontainer.json: 1:2: unexpected end of input\n"},
		{name: "support matrix", args: []string{"support-matrix"}, stdoutPart: "# Support matrix\n"},
		{name: "support matrix takes no arguments", args: []string{"support-matrix", "x"}, code: 2, stderr: usage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr strings.Builder
			code := run(tt.args, &stdout, &stderr)
			if code != tt.code {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.code, stderr.String())
			}
			if tt.stdoutPart != "" {
				if !strings.Contains(stdout.String(), tt.stdoutPart) {
					t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tt.stdoutPart)
				}
			} else if stdout.String() != tt.stdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.stdout)
			}
			if !strings.Contains(stderr.String(), tt.stderr) || (tt.stderr == "" && stderr.Len() > 0) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.stderr)
			}
		})
	}
}
