package jsonc

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		`{}`, `[]`, `null`, `"😀"`, `-0.5e-3`,
		"// syntax=x\n{\"a\": [1, 2,], /* c */ \"b\": {\"c\": true,},}",
		`{"a": 1, "a": 2}`, "\xef\xbb\xbf{}", `{"a" 1}`, "/*", `"\u12"`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		doc, err := Parse(src)

		// Plain JSON is a subset: encoding/json and this parser must agree
		// on whether it is valid and on what it decodes to.
		if json.Valid(src) {
			if err != nil {
				t.Fatalf("Parse rejected valid JSON %q: %v", src, err)
			}
			dec := json.NewDecoder(bytes.NewReader(src))
			dec.UseNumber()
			var want any
			if decErr := dec.Decode(&want); decErr != nil {
				t.Fatalf("encoding/json: %v", decErr)
			}
			if got := doc.Root.Interface(); !reflect.DeepEqual(got, want) {
				t.Fatalf("Parse(%q) = %#v, encoding/json = %#v", src, got, want)
			}
		}
		if err != nil {
			return
		}
		checkSpans(t, doc.Root, len(src))
	})
}

func checkSpans(t *testing.T, n *Node, size int) {
	t.Helper()
	if n.Start < 0 || n.Start >= n.End || n.End > size {
		t.Fatalf("node span [%d,%d) outside input of %d bytes", n.Start, n.End, size)
	}
	for _, e := range n.Elements {
		checkSpans(t, e, size)
	}
	for _, m := range n.Members {
		if m.KeyStart < n.Start || m.KeyEnd <= m.KeyStart || m.KeyEnd > m.Value.Start {
			t.Fatalf("key span [%d,%d) inconsistent", m.KeyStart, m.KeyEnd)
		}
		checkSpans(t, m.Value, size)
	}
}
