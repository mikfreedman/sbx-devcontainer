// Package transform holds one small transform per implemented
// devcontainer.json property. Transforms only record what they find in a
// State; State.Assemble builds the Kit descriptor once every property has
// been seen, so the result never depends on the order of the input.
package transform

import (
	"cmp"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
)

// Warning is a problem with the input that did not stop the translation.
// File is empty for devcontainer.json itself, and otherwise a path relative
// to its directory. Start and End span the offending input.
type Warning struct {
	File       string
	Message    string
	Start, End jsonc.Position
}

// Func is a transform: it reads one property and records into the
// context's State.
type Func func(ctx *Context, m jsonc.Member)

// userRank orders devcontainer.json's own contributions after every
// Feature's, as the dev container spec orders them.
const userRank = 1 << 30

// State accumulates everything the transforms record.
type State struct {
	dir      fs.FS
	warnings []Warning

	name     *string
	env      []envEntry
	ports    []portEntry
	labels   map[int]labelEntry
	volumes  []volumeEntry
	priv     []privEntry
	hooks    []hookEntry
	features []Feature
}

// NewState returns an empty State. dir is the directory holding
// devcontainer.json, from which local Features are read. It must not be nil.
func NewState(dir fs.FS) *State {
	return &State{dir: dir, labels: map[int]labelEntry{}}
}

// Context is one source document being walked: devcontainer.json, or a
// Feature's devcontainer-feature.json.
type Context struct {
	state *State
	doc   *jsonc.Document
	file  string
	rank  int
	// source names the document in messages, e.g. `Feature "go"`.
	source string
}

// Root returns the context for devcontainer.json itself.
func (s *State) Root(doc *jsonc.Document) *Context {
	return &Context{state: s, doc: doc, rank: userRank, source: "devcontainer.json"}
}

// location is a span of a source document, resolved to positions.
type location struct {
	file       string
	start, end jsonc.Position
}

func (c *Context) loc(start, end int) location {
	return location{file: c.file, start: c.doc.Position(start), end: c.doc.Position(end)}
}

func memberLoc(c *Context, m jsonc.Member) location { return c.loc(m.KeyStart, m.Value.End) }

func nodeLoc(c *Context, n *jsonc.Node) location { return c.loc(n.Start, n.End) }

func (s *State) warnAt(l location, format string, args ...any) {
	s.warnings = append(s.warnings, Warning{File: l.file, Message: fmt.Sprintf(format, args...), Start: l.start, End: l.end})
}

// Warnf records a warning spanning a whole member, key to value.
func (c *Context) Warnf(m jsonc.Member, format string, args ...any) {
	c.state.warnAt(memberLoc(c, m), format, args...)
}

func (c *Context) warnNode(n *jsonc.Node, format string, args ...any) {
	c.state.warnAt(nodeLoc(c, n), format, args...)
}

// Members returns an object's members with only the last of any repeated
// key kept, as JSON.parse would, and warns at each earlier occurrence.
// what names the object in the warning, e.g. `devcontainer property`.
func (c *Context) Members(n *jsonc.Node, what string) []jsonc.Member {
	last := make(map[string]int, len(n.Members))
	for i, m := range n.Members {
		last[m.Key] = i
	}
	out := make([]jsonc.Member, 0, len(last))
	for i, m := range n.Members {
		if last[m.Key] != i {
			c.Warnf(m, "%s %q is set more than once; only the last value is used", what, m.Key)
			continue
		}
		out = append(out, m)
	}
	return out
}

// expect reports whether n has the wanted kind, and warns if not.
func (c *Context) expect(n *jsonc.Node, want jsonc.Kind, what string) bool {
	if n.Kind == want {
		return true
	}
	c.warnNode(n, "%s must be %s, not %s; it was ignored", what, article(want), article(n.Kind))
	return false
}

func article(k jsonc.Kind) string {
	switch k {
	case jsonc.Array, jsonc.Object:
		return "an " + k.String()
	case jsonc.Null:
		return "null"
	default:
		return "a " + k.String()
	}
}

// devcontainerVariable matches the variables of the dev container spec
// (devcontainerjson-reference.md, "Variables in devcontainer.json"). A Kit
// has nothing to substitute for them, and a shell would misread them.
var devcontainerVariable = regexp.MustCompile(`\$\{(localEnv|containerEnv|localWorkspaceFolder|containerWorkspaceFolder|localWorkspaceFolderBasename|containerWorkspaceFolderBasename|devcontainerId)(:[^}]*)?\}`)

// usable reports whether a user string can be carried into the descriptor
// verbatim, and warns at n when it cannot. A Kit expands `${{ ... }}`
// anywhere in the descriptor, so a stray one would be read as an
// undeclared arg reference and fail the build.
func (c *Context) usable(n *jsonc.Node, s, what string) bool {
	if problem := unusable(s); problem != "" {
		c.warnNode(n, "%s %s; it was ignored", what, problem)
		return false
	}
	return true
}

// unusable says why s cannot be carried into the descriptor, or returns "".
func unusable(s string) string {
	switch {
	case strings.Contains(s, "${{"):
		return `contains "${{", which a Kit would read as an arg reference`
	case strings.ContainsRune(s, 0):
		return "contains a NUL character"
	case devcontainerVariable.MatchString(s):
		return "uses the devcontainer variable " + devcontainerVariable.FindString(s) + ", which has no Kit equivalent"
	default:
		return ""
	}
}

// Warnings returns every warning recorded so far, ordered by file and
// position.
func (s *State) Warnings() []Warning {
	out := slices.Clone(s.warnings)
	slices.SortStableFunc(out, func(a, b Warning) int {
		return cmp.Or(
			cmp.Compare(a.File, b.File),
			cmp.Compare(a.Start.Line, b.Start.Line),
			cmp.Compare(a.Start.Column, b.Start.Column),
		)
	})
	return out
}
