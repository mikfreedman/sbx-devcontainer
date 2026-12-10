package transform

import (
	"strings"
	"testing"
)

func TestParseMount(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		want    mount
		wantErr string
	}{
		{in: "target=/a", want: mount{typ: "volume", target: "/a"}},
		{in: "type=tmpfs,dst=/t", want: mount{typ: "tmpfs", target: "/t"}},
		{in: "src=n,destination=/d,Type=volume", want: mount{typ: "volume", source: "n", target: "/d"}},
		{in: "target=/r,readonly,consistency=cached", want: mount{typ: "volume", target: "/r", options: []string{"readonly", "consistency"}}},
		{in: "type=volume", wantErr: "no target"},
		{in: "target=", wantErr: `option "target" has no value`},
		{in: "type,target=/x", wantErr: `option "type" has no value`},
		{in: ",target=/x", wantErr: "empty option"},
		{in: `"target=/x"`, wantErr: "quoted values are not supported"},
	}
	for _, tt := range tests {
		got, err := parseMount(tt.in)
		if tt.wantErr != "" {
			if err == nil || err.Error() != tt.wantErr {
				t.Errorf("parseMount(%q) error = %v, want %q", tt.in, err, tt.wantErr)
			}
			continue
		}
		if err != nil || got.typ != tt.want.typ || got.source != tt.want.source || got.target != tt.want.target ||
			strings.Join(got.options, ",") != strings.Join(tt.want.options, ",") {
			t.Errorf("parseMount(%q) = %+v, %v; want %+v", tt.in, got, err, tt.want)
		}
	}
}

func FuzzParseMount(f *testing.F) {
	for _, seed := range []string{
		"source=cache,target=/cache,type=volume", "type=tmpfs,target=/t", "target=/r,readonly",
		"", ",", "=", "type=bind,src=/a,dst=/b", `"target=/x"`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		mt, err := parseMount(s)
		if err != nil {
			return
		}
		// A parsed mount always has a type and a target, and neither can
		// span a field separator.
		if mt.typ == "" || mt.target == "" || strings.Contains(mt.target, ",") || strings.Contains(mt.typ, ",") {
			t.Fatalf("parseMount(%q) = %+v", s, mt)
		}
	})
}
