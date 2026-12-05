package version

import "testing"

//nolint:paralleltest // mutates the package-level stamp
func TestString(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		revision string
		want     string
	}{
		{name: "unstamped build", version: "dev", want: "dev"},
		{name: "release without revision", version: "0.1.0", want: "0.1.0"},
		{name: "release with revision", version: "0.1.0", revision: "abc1234", want: "0.1.0 (abc1234)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldVersion, oldRevision := version, revision
			t.Cleanup(func() { version, revision = oldVersion, oldRevision })
			version, revision = tt.version, tt.revision

			if got := String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
