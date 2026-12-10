package mapping

import (
	"strings"
	"testing"
)

func TestWriteSupportMatrix(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	if err := WriteSupportMatrix(&b); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	for _, want := range []string{
		"# Support matrix\n",
		"| Property | Status | Kit output | Notes |\n|---|---|---|---|\n",
		"| `$schema` | ignored silently |  | ",
		"| `image` | not supported yet |  | ",
		"| `mounts` | partly supported | `com.docker.sandbox/volume@1` | ",
		"| `features` | partly supported | `com.docker.sandbox/lifecycle@1`, `build` | ",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("support matrix lacks %q:\n%s", want, got)
		}
	}
	if rows := strings.Count(got, "\n| `"); rows != len(Rules()) {
		t.Errorf("support matrix has %d rows, want one per rule (%d)", rows, len(Rules()))
	}
}

func TestStatusString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		status Status
		want   string
	}{
		{Unimplemented, "not supported yet"},
		{Inert, "ignored silently"},
		{Implemented, "supported"},
		{Partial, "partly supported"},
		{Status(99), "Status(99)"},
	}
	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("Status(%d).String() = %q, want %q", int(tt.status), got, tt.want)
		}
	}
}

func TestEscapeCell(t *testing.T) {
	t.Parallel()
	if got, want := escapeCell("a | b"), `a \| b`; got != want {
		t.Errorf("escapeCell = %q, want %q", got, want)
	}
}
