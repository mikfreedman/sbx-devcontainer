package mapping

import (
	"fmt"
	"io"
	"strings"
)

const supportHeader = `# Support matrix

<!-- Generated from internal/mapping by ` + "`mise run generate`" + `. Do not edit. -->

How each top-level ` + "`devcontainer.json`" + ` property is handled. A property
that is not listed here is not in the pinned dev container schema, and is
ignored with a warning.

| Property | Status | Kit output | Notes |
|---|---|---|---|
`

// WriteSupportMatrix writes docs/SUPPORT.md from the table.
func WriteSupportMatrix(w io.Writer) error {
	var b strings.Builder
	b.WriteString(supportHeader)
	for _, r := range table {
		emits := make([]string, len(r.Emits))
		for i, e := range r.Emits {
			emits[i] = "`" + e + "`"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", r.Property, r.Status, strings.Join(emits, ", "), escapeCell(r.Note))
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write support matrix: %w", err)
	}
	return nil
}

func escapeCell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
