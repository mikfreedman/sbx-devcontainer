package mapping

import (
	"fmt"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
	"github.com/mikfreedman/sbx-devcontainer/internal/kit"
)

// Warning is a problem with the input that did not stop the translation.
// Start and End span the offending property, key to value.
type Warning struct {
	Message    string
	Start, End jsonc.Position
}

// Result is a translated devcontainer.json.
type Result struct {
	Descriptor kit.Descriptor
	Warnings   []Warning
}

// Translate walks a devcontainer.json through the mapping table. It fails
// only on input that is not a JSONC object; anything it cannot translate is
// reported as a warning.
func Translate(src []byte) (*Result, error) {
	doc, err := jsonc.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("parse devcontainer.json: %w", err)
	}
	if doc.Root.Kind != jsonc.Object {
		pos := doc.Position(doc.Root.Start)
		return nil, fmt.Errorf("%d:%d: top-level value must be an object, found %s",
			pos.Line, pos.Column, doc.Root.Kind)
	}

	res := &Result{}
	members := doc.Root.Members
	last := make(map[string]int, len(members))
	for i, m := range members {
		last[m.Key] = i
	}
	for i, m := range members {
		warn := func(format string, args ...any) {
			res.Warnings = append(res.Warnings, Warning{
				Message: fmt.Sprintf(format, args...),
				Start:   doc.Position(m.KeyStart),
				End:     doc.Position(m.Value.End),
			})
		}
		if last[m.Key] != i {
			warn("devcontainer property %q is set more than once; only the last value is used", m.Key)
			continue
		}
		rule, ok := lookup(m.Key)
		switch {
		case !ok:
			warn("devcontainer property %q is not in the dev container schema and was ignored", m.Key)
		case rule.Status == Unimplemented:
			warn("devcontainer property %q is not supported yet and was ignored", m.Key)
		}
	}
	return res, nil
}
