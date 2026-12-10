package jsonc

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseValues(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want any
	}{
		{name: "null", src: `null`, want: nil},
		{name: "true", src: `true`, want: true},
		{name: "false", src: `false`, want: false},
		{name: "integer", src: `8080`, want: json.Number("8080")},
		{name: "negative float with exponent", src: `-1.5e+3`, want: json.Number("-1.5e+3")},
		{name: "zero", src: `0`, want: json.Number("0")},
		{name: "string", src: `"a"`, want: "a"},
		{name: "string escapes", src: `"\"\\\/\b\f\n\r\t"`, want: "\"\\/\b\f\n\r\t"},
		{name: "unicode escape", src: `"é"`, want: "é"},
		{name: "surrogate pair", src: `"😀"`, want: "😀"},
		{name: "lone surrogate", src: `"\ud83d"`, want: "�"},
		{name: "high surrogate then non-surrogate escape", src: `"\ud83dA"`, want: "�A"},
		{name: "invalid utf-8 is replaced", src: "\"\xff\"", want: "�"},
		{name: "empty object", src: `{}`, want: map[string]any{}},
		{name: "empty array", src: `[]`, want: []any{}},
		{
			name: "nested",
			src:  `{"a": [1, {"b": null}], "c": "d"}`,
			want: map[string]any{"a": []any{json.Number("1"), map[string]any{"b": nil}}, "c": "d"},
		},
		{name: "line comment", src: "// syntax=example\n{\"a\": 1}", want: map[string]any{"a": json.Number("1")}},
		{name: "block comment", src: `{/* x */"a"/**/:/* y */1}`, want: map[string]any{"a": json.Number("1")}},
		{name: "comment at end of input", src: "1 // done", want: json.Number("1")},
		{name: "trailing comma in object", src: `{"a": 1,}`, want: map[string]any{"a": json.Number("1")}},
		{name: "trailing comma in array", src: `[1, 2,]`, want: []any{json.Number("1"), json.Number("2")}},
		{name: "byte order mark", src: "\xef\xbb\xbf{}", want: map[string]any{}},
		{name: "duplicate keys keep the last", src: `{"a": 1, "a": 2}`, want: map[string]any{"a": json.Number("2")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			doc, err := Parse([]byte(tt.src))
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.src, err)
			}
			if got := doc.Root.Interface(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q) = %#v, want %#v", tt.src, got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		line int
		col  int
		msg  string
	}{
		{name: "empty input", src: ``, line: 1, col: 1, msg: "unexpected end of input"},
		{name: "only a comment", src: `// nothing`, line: 1, col: 11, msg: "unexpected end of input"},
		{name: "unterminated block comment", src: "{\n/* x", line: 2, col: 1, msg: "unterminated comment"},
		{name: "object cut off", src: `{`, line: 1, col: 2, msg: "unexpected end of input"},
		{name: "object cut off after comma", src: `{"a": 1,`, line: 1, col: 9, msg: "unexpected end of input"},
		{name: "lone slash", src: `/`, line: 1, col: 1, msg: `unexpected character '/'`},
		{name: "trailing data", src: `{} {}`, line: 1, col: 4, msg: "unexpected data after value"},
		{name: "missing colon", src: `{"a" 1}`, line: 1, col: 6, msg: "expected ':' after object key"},
		{name: "unquoted key", src: `{a: 1}`, line: 1, col: 2, msg: "expected string object key"},
		{name: "missing comma", src: `[1 2]`, line: 1, col: 4, msg: "expected ',' or ']'"},
		{name: "missing comma in object", src: `{"a": 1 "b": 2}`, line: 1, col: 9, msg: "expected ',' or '}'"},
		{name: "comma only in array", src: `[,]`, line: 1, col: 2, msg: "unexpected character ','"},
		{name: "comma only in object", src: `{,}`, line: 1, col: 2, msg: "expected string object key"},
		{name: "double trailing comma", src: `[1,,]`, line: 1, col: 4, msg: "unexpected character ','"},
		{name: "unterminated string", src: `"abc`, line: 1, col: 1, msg: "unterminated string"},
		{name: "control character in string", src: "\"a\tb\"", line: 1, col: 3, msg: "control character in string"},
		{name: "bad escape", src: `"\x"`, line: 1, col: 2, msg: `invalid escape '\x'`},
		{name: "short unicode escape", src: `"\u12"`, line: 1, col: 2, msg: `invalid \u escape`},
		{name: "leading zero", src: `01`, line: 1, col: 2, msg: "unexpected data after value"},
		{name: "bare minus", src: `-`, line: 1, col: 2, msg: "invalid number"},
		{name: "fraction without digits", src: `1.`, line: 1, col: 3, msg: "invalid number"},
		{name: "exponent without digits", src: `1e+`, line: 1, col: 4, msg: "invalid number"},
		{name: "misspelled literal", src: `nul`, line: 1, col: 1, msg: "unexpected character 'n'"},
		{name: "position on a later line", src: "{\n  \"a\": ?\n}", line: 2, col: 8, msg: "unexpected character '?'"},
		{name: "too deep", src: strings.Repeat("[", maxDepth+1), line: 1, col: maxDepth + 1, msg: "nesting too deep"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Parse([]byte(tt.src))
			var syntaxErr *SyntaxError
			if !errors.As(err, &syntaxErr) {
				t.Fatalf("Parse(%q) error = %v, want a *SyntaxError", tt.src, err)
			}
			if syntaxErr.Pos.Line != tt.line || syntaxErr.Pos.Column != tt.col || syntaxErr.Msg != tt.msg {
				t.Errorf("Parse(%q) error = %d:%d %q, want %d:%d %q",
					tt.src, syntaxErr.Pos.Line, syntaxErr.Pos.Column, syntaxErr.Msg, tt.line, tt.col, tt.msg)
			}
		})
	}
}

func TestSyntaxErrorMessage(t *testing.T) {
	t.Parallel()
	_, err := Parse([]byte("{\n  x"))
	if err == nil {
		t.Fatal("Parse succeeded, want an error")
	}
	if got, want := err.Error(), "2:3: expected string object key"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestOffsets(t *testing.T) {
	t.Parallel()
	src := "// syntax=x\n{\n  \"name\": \"demo\",\n  \"ports\": [1, 2]\n}\n"
	doc, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	root := doc.Root
	if root.Kind != Object || src[root.Start:root.End] != "{\n  \"name\": \"demo\",\n  \"ports\": [1, 2]\n}" {
		t.Fatalf("root = %v %q", root.Kind, src[root.Start:root.End])
	}
	if len(root.Members) != 2 {
		t.Fatalf("root has %d members, want 2", len(root.Members))
	}
	name := root.Members[0]
	if got := src[name.KeyStart:name.KeyEnd]; got != `"name"` {
		t.Errorf("key span = %q, want %q", got, `"name"`)
	}
	if got := src[name.Value.Start:name.Value.End]; got != `"demo"` {
		t.Errorf("value span = %q, want %q", got, `"demo"`)
	}
	if got, want := doc.Position(name.KeyStart), (Position{Line: 3, Column: 3}); got != want {
		t.Errorf("Position(key) = %+v, want %+v", got, want)
	}
	ports := root.Members[1].Value
	if ports.Kind != Array || len(ports.Elements) != 2 || src[ports.Elements[1].Start:ports.Elements[1].End] != "2" {
		t.Errorf("ports = %v with %d elements", ports.Kind, len(ports.Elements))
	}
	if got, want := doc.Position(len(src)), (Position{Line: 6, Column: 1}); got != want {
		t.Errorf("Position(end) = %+v, want %+v", got, want)
	}
}

func TestKindString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		kind Kind
		want string
	}{
		{Null, "null"},
		{Bool, "boolean"},
		{Number, "number"},
		{String, "string"},
		{Array, "array"},
		{Object, "object"},
		{Kind(99), "Kind(99)"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(tt.kind), got, tt.want)
		}
	}
}
