package transform

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
)

// envLayer orders the sources of one environment, lowest precedence first:
// Feature containerEnv, then devcontainer.json containerEnv, then remoteEnv.
type envLayer int

const (
	layerFeature envLayer = iota
	layerContainer
	layerRemote
)

type envEntry struct {
	name, value string
	// source names where the value came from, for clash warnings.
	source string
	layer  envLayer
	rank   int
	loc    location
}

// envName is the Kit grammar for arg keys and environment names alike.
var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// runtimeEnv are names the sandbox runtime sets itself (sbx@1).
var runtimeEnv = []string{"IS_SANDBOX", "SANDBOX_ID", "SANDBOX_NAME", "WORKSPACE_DIR"}

// ContainerEnv translates containerEnv to args exported with env.
func ContainerEnv(c *Context, m jsonc.Member) {
	layer := layerContainer
	if c.rank != userRank {
		layer = layerFeature
	}
	c.env(m, layer, "containerEnv")
}

// RemoteEnv translates remoteEnv like containerEnv. A sandbox has one
// environment, so remoteEnv wins a clash; README.md documents why.
func RemoteEnv(c *Context, m jsonc.Member) {
	c.env(m, layerRemote, "remoteEnv")
}

func (c *Context) env(m jsonc.Member, layer envLayer, property string) {
	if !c.expect(m.Value, jsonc.Object, property) {
		return
	}
	for _, e := range c.Members(m.Value, property+" variable") {
		what := fmt.Sprintf("%s %q", property, e.Key)
		switch {
		case !envName.MatchString(e.Key):
			c.Warnf(e, "%s is not a variable name a Kit accepts (letters, digits and underscores, "+
				"not starting with a digit); it was ignored", what)
		case slices.Contains(runtimeEnv, e.Key):
			c.Warnf(e, "%s is set by the sandbox runtime and cannot be overridden; it was ignored", what)
		case layer == layerFeature && e.Value.Kind == jsonc.String && strings.Contains(e.Value.String, "$"):
			// A Feature's containerEnv becomes a Dockerfile ENV in a dev
			// container, where ${PATH} expands; a Kit arg would keep it literal.
			c.Warnf(e, "%s refers to another variable, which a dev container expands at build and a Kit cannot; it was ignored", what)
		case e.Value.Kind == jsonc.Null && layer == layerRemote:
			c.Warnf(e, "%s is null, which would unset the variable; a Kit cannot unset one, so it was ignored", what)
		case !c.expect(e.Value, jsonc.String, what) || !c.usable(e.Value, e.Value.String, what):
		default:
			c.state.env = append(c.state.env, envEntry{
				name: e.Key, value: e.Value.String, source: c.source + " " + property,
				layer: layer, rank: c.rank, loc: memberLoc(c, e),
			})
		}
	}
}
