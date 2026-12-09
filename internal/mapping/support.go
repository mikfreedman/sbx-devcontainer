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

| Property | Status | Notes |
|---|---|---|
`

// WriteSupportMatrix writes docs/SUPPORT.md from the table.
func WriteSupportMatrix(w io.Writer) error {
	var b strings.Builder
	b.WriteString(supportHeader)
	for _, r := range table {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", r.Property, r.Status, escapeCell(r.Note))
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write support matrix: %w", err)
	}
	return nil
}

func escapeCell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
