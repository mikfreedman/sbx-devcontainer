package transform

import (
	"cmp"
	"slices"
	"strings"

	"github.com/mikfreedman/sbx-devcontainer/internal/kit"
)

// Assemble builds the descriptor from everything recorded, and returns it
// with the Features to stage and every warning.
func (s *State) Assemble() (kit.Descriptor, []Feature, []Warning) {
	d := kit.Descriptor{DisplayName: defaultName}
	if s.name != nil && *s.name != "" {
		d.DisplayName = *s.name
	}
	envNames := s.assembleEnv(&d)
	if len(s.priv) > 0 {
		priv := slices.Clone(s.priv)
		slices.SortStableFunc(priv, func(a, b privEntry) int { return cmp.Compare(a.rank, b.rank) })
		reasons := make([]string, len(priv))
		for i, p := range priv {
			reasons[i] = p.reason
		}
		d.Capabilities = append(d.Capabilities, kit.Capability{
			Type: kit.TypePrivileged, Description: strings.Join(reasons, "; "),
		})
	}
	d.Capabilities = append(d.Capabilities, s.assemblePorts()...)
	d.Capabilities = append(d.Capabilities, s.assembleVolumes()...)
	if lc, ok := s.assembleLifecycle(envNames); ok {
		d.Capabilities = append(d.Capabilities, lc)
	}
	if len(s.features) > 0 {
		d.Build = "FROM scratch\nCOPY --from=" + FeaturesContext + " / " + FeatureRoot + "/\n"
	}
	return d, slices.Clone(s.features), s.Warnings()
}

// assembleEnv turns the environment into args exported with env, the
// highest-precedence source winning each name, and returns the names.
// Later sources overriding earlier ones is ordinary dev container merging;
// only remoteEnv overriding containerEnv differs from it, so only that
// warns.
func (s *State) assembleEnv(d *kit.Descriptor) []string {
	entries := slices.Clone(s.env)
	slices.SortStableFunc(entries, func(a, b envEntry) int {
		return cmp.Or(cmp.Compare(a.layer, b.layer), cmp.Compare(a.rank, b.rank))
	})
	winners := map[string]envEntry{}
	for _, e := range entries {
		if prev, ok := winners[e.name]; ok && e.layer == layerRemote && prev.layer != layerRemote {
			s.warnAt(e.loc, "%s sets %q, which %s also sets; this value is used", e.source, e.name, prev.source)
		}
		winners[e.name] = e
	}
	if len(winners) == 0 {
		return nil
	}
	d.Args = make(map[string]kit.Arg, len(winners))
	names := make([]string, 0, len(winners))
	for name, e := range winners {
		d.Args[name] = kit.Arg{Default: &e.value, Env: name}
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (s *State) assemblePorts() []kit.Capability {
	ports := make([]int, 0, len(s.ports))
	for _, p := range s.ports {
		ports = append(ports, p.port)
	}
	slices.Sort(ports)
	ports = slices.Compact(ports)
	for port, l := range s.labels {
		if !slices.Contains(ports, port) {
			s.warnAt(l.loc, "the label %q is for port %d, which is not forwarded; it was ignored", l.label, port)
		}
	}
	out := make([]kit.Capability, 0, len(ports))
	for _, port := range ports {
		out = append(out, kit.Capability{Type: kit.TypePort, Config: kit.Port{Name: s.labels[port].label, Container: port}})
	}
	return out
}

// assembleVolumes merges mounts by path. Matching requests collapse; for
// conflicting ones the highest-precedence source wins, with a warning.
func (s *State) assembleVolumes() []kit.Capability {
	entries := slices.Clone(s.volumes)
	slices.SortStableFunc(entries, func(a, b volumeEntry) int { return cmp.Compare(a.rank, b.rank) })
	byPath := map[string]volumeEntry{}
	for _, v := range entries {
		if prev, ok := byPath[v.path]; ok && prev.tmpfs != v.tmpfs {
			s.warnAt(v.loc, "mount at %q conflicts with an earlier mount at the same path; this one is used", v.path)
		}
		byPath[v.path] = v
	}
	paths := make([]string, 0, len(byPath))
	for p := range byPath {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	out := make([]kit.Capability, 0, len(paths))
	for _, p := range paths {
		out = append(out, kit.Capability{Type: kit.TypeVolume, Config: kit.Volume{Path: p, Tmpfs: byPath[p].tmpfs}})
	}
	return out
}

// assembleLifecycle orders hooks as the dev container spec runs them:
// Feature installs, then each lifecycle command with Features' commands
// before devcontainer.json's. Hooks see only the env they declare, so each
// declares the workspace and every translated variable.
func (s *State) assembleLifecycle(envNames []string) (kit.Capability, bool) {
	if len(s.hooks) == 0 {
		return kit.Capability{}, false
	}
	hooks := slices.Clone(s.hooks)
	slices.SortFunc(hooks, func(a, b hookEntry) int {
		return cmp.Or(cmp.Compare(a.kind, b.kind), cmp.Compare(a.rank, b.rank), cmp.Compare(a.seq, b.seq))
	})
	env := append([]string{"WORKSPACE_DIR"}, envNames...)
	slices.Sort(env)
	var lc kit.Lifecycle
	for _, h := range hooks {
		hook := h.hook
		hook.Env = env
		if h.kind == kindPostStart {
			lc.Startup = append(lc.Startup, hook)
		} else {
			lc.Install = append(lc.Install, hook)
		}
	}
	return kit.Capability{Type: kit.TypeLifecycle, Config: lc}, true
}
