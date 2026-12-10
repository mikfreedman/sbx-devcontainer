package mapping

import (
	"fmt"
	"io/fs"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
	"github.com/mikfreedman/sbx-devcontainer/internal/kit"
	"github.com/mikfreedman/sbx-devcontainer/internal/transform"
)

// Warning is a problem with the input that did not stop the translation.
type Warning = transform.Warning

// Result is a translated devcontainer.json.
type Result struct {
	Descriptor kit.Descriptor
	// Features are the local Features to stage into the mixin layer.
	Features []transform.Feature
	Warnings []Warning
}

// Translate walks a devcontainer.json through the mapping table. dir is the
// directory holding it, from which local Features are read. Translate fails
// only on input that is not a JSONC object; anything it cannot translate is
// reported as a warning.
func Translate(src []byte, dir fs.FS) (*Result, error) {
	doc, err := jsonc.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("parse devcontainer.json: %w", err)
	}
	if doc.Root.Kind != jsonc.Object {
		pos := doc.Position(doc.Root.Start)
		return nil, fmt.Errorf("%d:%d: top-level value must be an object, found %s",
			pos.Line, pos.Column, doc.Root.Kind)
	}

	state := transform.NewState(dir)
	ctx := state.Root(doc)
	for _, m := range ctx.Members(doc.Root, "devcontainer property") {
		rule, ok := lookup(m.Key)
		switch {
		case !ok:
			ctx.Warnf(m, "devcontainer property %q is not in the dev container schema and was ignored", m.Key)
		case rule.Apply != nil:
			rule.Apply(ctx, m)
		case rule.Status == Unimplemented:
			ctx.Warnf(m, "devcontainer property %q is not supported yet and was ignored", m.Key)
		}
	}
	res := &Result{}
	res.Descriptor, res.Features, res.Warnings = state.Assemble()
	return res, nil
}
