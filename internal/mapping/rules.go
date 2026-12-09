// Package mapping holds the table that classifies every top-level
// devcontainer.json property, and walks a document through it. The table is
// the single source of truth for runtime behaviour, docs/SUPPORT.md and the
// schema-coverage test.
package mapping

import (
	"slices"
	"strconv"
	"strings"
)

// Status says how a property is handled.
type Status int

const (
	// Unimplemented properties are ignored with a warning.
	Unimplemented Status = iota
	// Inert properties carry no behaviour and are ignored silently.
	Inert
)

func (s Status) String() string {
	switch s {
	case Unimplemented:
		return "not supported yet"
	case Inert:
		return "ignored silently"
	default:
		return "Status(" + strconv.Itoa(int(s)) + ")"
	}
}

// Rule classifies one top-level devcontainer.json property.
type Rule struct {
	Property string
	Status   Status
	// Note is one line for the support matrix.
	Note string
}

const (
	notePlannedInstallHook = "Planned: a `lifecycle@1` install hook."
	noteWorkloadImage      = "The workload owns the image; a mixin only overlays it."
	noteLegacyBuild        = "Legacy build property. " + noteWorkloadImage
	noteRuntime            = "Owned by the workload and the runtime, not by a mixin."
	noteCompose            = "Compose-based dev containers are not supported."
	noteNoEquivalent       = "No Kit equivalent."
)

// table is sorted by property. Every property of the pinned schema has
// exactly one entry; coverage_test.go enforces both directions.
var table = []Rule{
	{Property: "$schema", Status: Inert, Note: "Carries no behaviour."},
	{Property: "additionalProperties", Note: "Not a real property: the upstream schema lists it among the properties by mistake."},
	{Property: "appPort", Note: "Planned: `port@1`, merged with `forwardPorts`."},
	{Property: "build", Note: noteWorkloadImage},
	{Property: "capAdd", Note: noteNoEquivalent},
	{Property: "containerEnv", Note: "Planned: `args` with `env`."},
	{Property: "containerUser", Note: noteRuntime},
	{Property: "context", Note: noteLegacyBuild},
	{Property: "customizations", Note: "Tool-specific settings. " + noteNoEquivalent},
	{Property: "dockerComposeFile", Note: noteCompose},
	{Property: "dockerFile", Note: noteLegacyBuild},
	{Property: "features", Note: "Planned: local Features (`./path`) installed by a `lifecycle@1` install hook. Other Features will warn."},
	{Property: "forwardPorts", Note: "Planned: `port@1`."},
	{Property: "hostRequirements", Note: "A host minimum is not a workload limit, so it is not mapped to `resources@1` without a runtime spike."},
	{Property: "image", Note: noteWorkloadImage},
	{Property: "init", Note: noteRuntime},
	{Property: "initializeCommand", Note: "Runs on the host, which a Kit must never do."},
	{Property: "mounts", Note: "Planned: volume and tmpfs mounts as `volume@1`. Bind mounts will warn, because a Kit cannot name a host path."},
	{Property: "name", Note: "Planned: `displayName`."},
	{Property: "onCreateCommand", Note: notePlannedInstallHook},
	{Property: "otherPortsAttributes", Note: noteNoEquivalent},
	{Property: "overrideCommand", Note: noteRuntime},
	{Property: "overrideFeatureInstallOrder", Note: "Features will install in declaration order."},
	{Property: "portsAttributes", Note: "Planned: `label` as the `port@1` name. Other attributes will warn."},
	{Property: "postAttachCommand", Note: "`lifecycle@1` has no per-attach hook."},
	{Property: "postCreateCommand", Note: notePlannedInstallHook},
	{Property: "postStartCommand", Note: "Planned: a `lifecycle@1` startup hook."},
	{Property: "privileged", Note: "Planned: `privileged@1`."},
	{Property: "remoteEnv", Note: "Planned: `args` with `env`, merged with `containerEnv`."},
	{Property: "remoteUser", Note: noteRuntime},
	{Property: "runArgs", Note: "Docker CLI arguments. " + noteNoEquivalent},
	{Property: "runServices", Note: noteCompose},
	{Property: "secrets", Note: "Possible later as `credential@1`; needs design."},
	{Property: "securityOpt", Note: noteNoEquivalent},
	{Property: "service", Note: noteCompose},
	{Property: "shutdownAction", Note: noteRuntime},
	{Property: "updateContentCommand", Note: notePlannedInstallHook},
	{Property: "updateRemoteUserUID", Note: noteRuntime},
	{Property: "userEnvProbe", Note: noteNoEquivalent},
	{Property: "waitFor", Note: "Orders dev tool attachment. " + noteNoEquivalent},
	{Property: "workspaceFolder", Note: noteRuntime},
	{Property: "workspaceMount", Note: noteRuntime},
}

// Rules returns the table, sorted by property.
func Rules() []Rule {
	return slices.Clone(table)
}

func lookup(property string) (Rule, bool) {
	i, ok := slices.BinarySearchFunc(table, property, func(r Rule, p string) int {
		return strings.Compare(r.Property, p)
	})
	if !ok {
		return Rule{}, false
	}
	return table[i], true
}
