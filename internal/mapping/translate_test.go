package mapping

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
)

func TestTranslateWarnings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want []Warning
	}{
		{name: "empty object", src: `{}`},
		{name: "inert property", src: `{"$schema": "x"}`},
		{
			name: "unimplemented property spans key to value",
			src:  "{\n  \"image\": \"debian\"\n}",
			want: []Warning{{
				Message: `devcontainer property "image" is not supported yet and was ignored`,
				Start:   jsonc.Position{Line: 2, Column: 3},
				End:     jsonc.Position{Line: 2, Column: 20},
			}},
		},
		{
			name: "unknown property",
			src:  `{"imgae": 1}`,
			want: []Warning{{
				Message: `devcontainer property "imgae" is not in the dev container schema and was ignored`,
				Start:   jsonc.Position{Line: 1, Column: 2},
				End:     jsonc.Position{Line: 1, Column: 12},
			}},
		},
		{
			name: "repeated property warns at the earlier occurrence",
			src:  `{"$schema": "a", "$schema": "b"}`,
			want: []Warning{{
				Message: `devcontainer property "$schema" is set more than once; only the last value is used`,
				Start:   jsonc.Position{Line: 1, Column: 2},
				End:     jsonc.Position{Line: 1, Column: 16},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res, err := Translate([]byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(res.Warnings, tt.want) {
				t.Errorf("warnings = %+v, want %+v", res.Warnings, tt.want)
			}
		})
	}
}

func TestTranslateErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want string
	}{
		{name: "malformed", src: `{"a": }`, want: "1:7: unexpected character '}'"},
		{name: "array", src: "\n[]", want: "2:1: top-level value must be an object, found array"},
		{name: "string", src: `"x"`, want: "1:1: top-level value must be an object, found string"},
		{name: "number", src: `1`, want: "1:1: top-level value must be an object, found number"},
		{name: "null", src: `null`, want: "1:1: top-level value must be an object, found null"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Translate([]byte(tt.src))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Translate(%q) error = %v, want one containing %q", tt.src, err, tt.want)
			}
		})
	}
}
