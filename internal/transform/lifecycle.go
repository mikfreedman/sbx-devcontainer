package transform

import (
	"fmt"
	"strings"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
	"github.com/mikfreedman/sbx-devcontainer/internal/kit"
)

// hookKind orders hooks as the dev container spec runs them.
type hookKind int

const (
	kindFeatureInstall hookKind = iota
	kindOnCreate
	kindUpdateContent
	kindPostCreate
	kindPostStart
)

type hookEntry struct {
	kind hookKind
	rank int
	seq  int
	hook kit.Hook
}

// The four lifecycle commands. The first three become install hooks, run
// once at create; postStartCommand becomes a startup hook, run every boot.
var (
	OnCreateCommand      = command(kindOnCreate, "onCreateCommand")
	UpdateContentCommand = command(kindUpdateContent, "updateContentCommand")
	PostCreateCommand    = command(kindPostCreate, "postCreateCommand")
	PostStartCommand     = command(kindPostStart, "postStartCommand")
)

// agentUser runs lifecycle commands, as remoteUser would in a dev
// container. Install hooks default to root, so it is always stated.
const agentUser = "agent"

// workdir moves a hook into the workspace, where the dev container spec
// runs lifecycle commands. With no workspace assigned the runtime leaves
// WORKSPACE_DIR unset, and the hook runs in the agent's home instead.
const workdir = `cd "${WORKSPACE_DIR:-$HOME}" || exit`

func command(kind hookKind, property string) Func {
	return func(c *Context, m jsonc.Member) {
		switch m.Value.Kind {
		case jsonc.String, jsonc.Array:
			c.addCommand(kind, property, m.Value)
		case jsonc.Object:
			members := c.Members(m.Value, property+" command")
			if len(members) > 1 {
				c.Warnf(m, "%s runs its %d commands one after another, not in parallel", property, len(members))
			}
			for _, e := range members {
				// The name lands in the hook's description.
				if problem := unusable(e.Key); problem != "" {
					c.Warnf(e, "%s command name %q %s; it was ignored", property, e.Key, problem)
					continue
				}
				c.addCommand(kind, fmt.Sprintf("%s %q", property, e.Key), e.Value)
			}
		default:
			c.warnNode(m.Value, "%s must be a string, an array or an object, not %s; it was ignored", property, article(m.Value.Kind))
		}
	}
}

func (c *Context) addCommand(kind hookKind, what string, n *jsonc.Node) {
	argv, ok := c.commandArgv(what, n)
	if !ok {
		return
	}
	c.state.hooks = append(c.state.hooks, hookEntry{
		kind: kind, rank: c.rank, seq: len(c.state.hooks),
		hook: kit.Hook{Command: argv, User: agentUser, Description: c.source + " " + what},
	})
}

// commandArgv wraps a command so it runs in the workspace. A string runs
// through sh, as in a dev container; an array is passed to exec unchanged,
// as positional parameters, so no shell ever reparses it.
func (c *Context) commandArgv(what string, n *jsonc.Node) ([]string, bool) {
	switch n.Kind {
	case jsonc.String:
		if strings.TrimSpace(n.String) == "" {
			c.warnNode(n, "%s is empty; it was ignored", what)
			return nil, false
		}
		if !c.usable(n, n.String, what) {
			return nil, false
		}
		return []string{"sh", "-c", workdir + "\n" + n.String}, true
	case jsonc.Array:
		if len(n.Elements) == 0 {
			c.warnNode(n, "%s is empty; it was ignored", what)
			return nil, false
		}
		argv := []string{"sh", "-c", workdir + "\nexec \"$@\"", "sh"}
		for _, e := range n.Elements {
			if !c.expect(e, jsonc.String, what+" argument") || !c.usable(e, e.String, what) {
				return nil, false
			}
			argv = append(argv, e.String)
		}
		return argv, true
	default:
		c.warnNode(n, "%s must be a string or an array, not %s; it was ignored", what, article(n.Kind))
		return nil, false
	}
}
