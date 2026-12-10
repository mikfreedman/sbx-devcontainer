package transform

import "github.com/mikfreedman/sbx-devcontainer/internal/jsonc"

type privEntry struct {
	rank   int
	reason string
}

// Privileged translates privileged: true to privileged@1. It is the
// strongest request a Kit can make, so it is also announced as a warning.
func Privileged(c *Context, m jsonc.Member) {
	if !c.expect(m.Value, jsonc.Bool, "privileged") || !m.Value.Bool {
		return
	}
	c.state.priv = append(c.state.priv, privEntry{rank: c.rank, reason: c.source + ` sets "privileged": true`})
	c.Warnf(m, "privileged: true asks for a privileged sandbox, which removes most of its isolation; "+
		"whoever creates the sandbox must approve it")
}
