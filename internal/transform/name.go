package transform

import "github.com/mikfreedman/sbx-devcontainer/internal/jsonc"

// defaultName is the display name when devcontainer.json gives none.
const defaultName = "Dev Container"

// Name translates name to the descriptor's displayName.
func Name(c *Context, m jsonc.Member) {
	if !c.expect(m.Value, jsonc.String, "name") || !c.usable(m.Value, m.Value.String, "name") {
		return
	}
	name := m.Value.String
	c.state.name = &name
}
