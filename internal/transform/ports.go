package transform

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
)

type portEntry struct {
	port int
	loc  location
}

type labelEntry struct {
	label string
	loc   location
}

var (
	digits            = regexp.MustCompile(`^\d+$`)
	hostContainerPort = regexp.MustCompile(`^(\d+):(\d+)$`)
)

// ForwardPorts translates integer forwardPorts entries to port@1.
func ForwardPorts(c *Context, m jsonc.Member) {
	if !c.expect(m.Value, jsonc.Array, "forwardPorts") {
		return
	}
	for _, e := range m.Value.Elements {
		switch e.Kind {
		case jsonc.Number:
			c.addPort(e, e.Number.String(), "forwardPorts entry")
		case jsonc.String:
			c.warnNode(e, "forwardPorts entry %q forwards a port of another host, which a Kit cannot do; it was ignored", e.String)
		default:
			c.warnNode(e, "forwardPorts entry must be a number or a string, not %s; it was ignored", article(e.Kind))
		}
	}
}

// AppPort translates appPort, the legacy spelling of published ports, to
// port@1. It accepts a number, "port", or "host:container"; the runtime
// chooses host ports, so the host half of a pair is dropped.
func AppPort(c *Context, m jsonc.Member) {
	items := []*jsonc.Node{m.Value}
	if m.Value.Kind == jsonc.Array {
		items = m.Value.Elements
	}
	for _, e := range items {
		switch {
		case e.Kind == jsonc.Number:
			c.addPort(e, e.Number.String(), "appPort")
		case e.Kind == jsonc.String && digits.MatchString(e.String):
			c.addPort(e, e.String, "appPort")
		case e.Kind == jsonc.String && hostContainerPort.MatchString(e.String):
			parts := hostContainerPort.FindStringSubmatch(e.String)
			if c.addPort(e, parts[2], "appPort") {
				c.warnNode(e, "appPort %q publishes container port %s; the sandbox runtime chooses the host port, so %s was dropped",
					e.String, parts[2], parts[1])
			}
		case e.Kind == jsonc.String:
			c.warnNode(e, "appPort %q is not a port or a \"host:container\" pair; it was ignored", e.String)
		default:
			c.warnNode(e, "appPort must be a number, a string or an array of them, not %s; it was ignored", article(e.Kind))
		}
	}
}

// addPort records a port given as decimal text, or warns.
func (c *Context) addPort(n *jsonc.Node, text, what string) bool {
	port, ok := parsePort(text)
	if !ok {
		c.warnNode(n, "%s %s is not a port number from 1 to 65535; it was ignored", what, text)
		return false
	}
	c.state.ports = append(c.state.ports, portEntry{port: port, loc: nodeLoc(c, n)})
	return true
}

func parsePort(text string) (int, bool) {
	if !digits.MatchString(text) {
		return 0, false
	}
	port, err := strconv.Atoi(text)
	return port, err == nil && port >= 1 && port <= 65535
}

// PortsAttributes translates the label of a single forwarded port to the
// port@1 name. Every other attribute, and every range or pattern key, warns.
func PortsAttributes(c *Context, m jsonc.Member) {
	if !c.expect(m.Value, jsonc.Object, "portsAttributes") {
		return
	}
	for _, e := range c.Members(m.Value, "portsAttributes port") {
		port, ok := parsePort(e.Key)
		if !ok {
			c.Warnf(e, "portsAttributes %q is not a single port number from 1 to 65535; it was ignored", e.Key)
			continue
		}
		what := fmt.Sprintf("portsAttributes %q", e.Key)
		if !c.expect(e.Value, jsonc.Object, what) {
			continue
		}
		for _, a := range c.Members(e.Value, what+" attribute") {
			if a.Key != "label" {
				c.Warnf(a, "%s attribute %q has no Kit equivalent and was ignored", what, a.Key)
				continue
			}
			if c.expect(a.Value, jsonc.String, what+" label") && c.usable(a.Value, a.Value.String, what+" label") {
				c.state.labels[port] = labelEntry{label: a.Value.String, loc: memberLoc(c, a)}
			}
		}
	}
}
