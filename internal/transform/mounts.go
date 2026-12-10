package transform

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/mikfreedman/sbx-devcontainer/internal/jsonc"
)

type volumeEntry struct {
	path  string
	tmpfs bool
	rank  int
	loc   location
}

// Mount types and keys used in more than one place.
const (
	mountVolume = "volume"
	mountSource = "source"
	mountTarget = "target"
	mountType   = "type"
)

// mount is one devcontainer mount, in either spelling.
type mount struct {
	typ, source, target string
	// options are the keys of every other option given.
	options []string
}

// Mounts translates volume and tmpfs mounts to volume@1. Bind mounts warn,
// because a Kit cannot name a host path.
func Mounts(c *Context, m jsonc.Member) {
	if !c.expect(m.Value, jsonc.Array, "mounts") {
		return
	}
	for _, e := range m.Value.Elements {
		switch e.Kind {
		case jsonc.String:
			mt, err := parseMount(e.String)
			if err != nil {
				c.warnNode(e, "mount %q cannot be read: %v; it was ignored", e.String, err)
				continue
			}
			c.addMount(e, mt)
		case jsonc.Object:
			if mt, ok := c.mountObject(e); ok {
				c.addMount(e, mt)
			}
		default:
			c.warnNode(e, "mount must be a string or an object, not %s; it was ignored", article(e.Kind))
		}
	}
}

// parseMount reads the docker --mount spelling: comma-separated key=value
// options, of which type, source and target matter here.
func parseMount(s string) (mount, error) {
	if strings.Contains(s, `"`) {
		return mount{}, errors.New("quoted values are not supported")
	}
	mt := mount{typ: mountVolume}
	for field := range strings.SplitSeq(s, ",") {
		key, value, hasValue := strings.Cut(field, "=")
		key = strings.ToLower(strings.TrimSpace(key))
		switch key {
		case "":
			return mount{}, errors.New("empty option")
		case mountType, mountSource, "src", mountTarget, "destination", "dst":
			if !hasValue || value == "" {
				return mount{}, fmt.Errorf("option %q has no value", key)
			}
		}
		switch key {
		case mountType:
			mt.typ = value
		case mountSource, "src":
			mt.source = value
		case mountTarget, "destination", "dst":
			mt.target = value
		default:
			mt.options = append(mt.options, key)
		}
	}
	if mt.target == "" {
		return mount{}, errors.New("no target")
	}
	return mt, nil
}

// mountObject reads the {type, source, target} spelling.
func (c *Context) mountObject(n *jsonc.Node) (mount, bool) {
	var mt mount
	for _, f := range c.Members(n, "mount property") {
		var dst *string
		switch f.Key {
		case mountType:
			dst = &mt.typ
		case mountSource:
			dst = &mt.source
		case mountTarget:
			dst = &mt.target
		default:
			mt.options = append(mt.options, f.Key)
			continue
		}
		if !c.expect(f.Value, jsonc.String, "mount "+f.Key) {
			return mount{}, false
		}
		*dst = f.Value.String
	}
	if mt.typ == "" || mt.target == "" {
		c.warnNode(n, "mount needs a type and a target; it was ignored")
		return mount{}, false
	}
	return mt, true
}

func (c *Context) addMount(n *jsonc.Node, mt mount) {
	switch mt.typ {
	case mountVolume, "tmpfs":
	case "bind":
		c.warnNode(n, "bind mount of %q needs a host path, which a Kit cannot name; it was ignored", mt.target)
		return
	default:
		c.warnNode(n, "mount type %q is not supported; it was ignored", mt.typ)
		return
	}
	if !c.usable(n, mt.target, "mount target") {
		return
	}
	target := path.Clean(mt.target)
	if !path.IsAbs(target) || target == "/" {
		c.warnNode(n, "mount target %q must be an absolute path below /; it was ignored", mt.target)
		return
	}
	if mt.source != "" && mt.typ == mountVolume {
		c.warnNode(n, "mount source %q was dropped: a Kit volume belongs to one sandbox and is named by its path", mt.source)
	}
	for _, o := range mt.options {
		c.warnNode(n, "mount option %q has no Kit equivalent and was ignored", o)
	}
	c.state.volumes = append(c.state.volumes, volumeEntry{
		path: target, tmpfs: mt.typ == "tmpfs", rank: c.rank, loc: nodeLoc(c, n),
	})
}
