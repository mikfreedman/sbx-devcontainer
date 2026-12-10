// Package mapping holds the table that classifies every top-level
// devcontainer.json property, and walks a document through it. The table is
// the single source of truth for runtime behaviour, docs/SUPPORT.md and the
// schema-coverage test.
package mapping

import (
	"slices"
	"strconv"
	"strings"

	"github.com/mikfreedman/sbx-devcontainer/internal/kit"
	"github.com/mikfreedman/sbx-devcontainer/internal/transform"
)

// Status says how a property is handled.
type Status int

const (
	// Unimplemented properties are ignored with a warning.
	Unimplemented Status = iota
	// Inert properties carry no behaviour and are ignored silently.
	Inert
	// Implemented properties are translated.
	Implemented
	// Partial properties are translated, except for some forms, which warn.
	Partial
)

func (s Status) String() string {
	switch s {
	case Unimplemented:
		return "not supported yet"
	case Inert:
		return "ignored silently"
	case Implemented:
		return "supported"
	case Partial:
		return "partly supported"
	default:
		return "Status(" + strconv.Itoa(int(s)) + ")"
	}
}

// Rule classifies one top-level devcontainer.json property.
type Rule struct {
	Property string
	Status   Status
	// Emits lists the capability types and descriptor fields produced.
	Emits []string
	// Apply translates the property; nil unless Implemented or Partial.
	Apply transform.Func
	// Note is one line for the support matrix.
	Note string
}

// Descriptor fields a rule can emit besides capabilities.
const (
	fieldArgs        = "args"
	fieldBuild       = "build"
	fieldDisplayName = "displayName"
)

const (
	noteInstallHook   = "An install hook, run once at create as the agent in the workspace, after Feature installs."
	noteWorkloadImage = "The workload owns the image; a mixin only overlays it."
	noteLegacyBuild   = "Legacy build property. " + noteWorkloadImage
	noteRuntime       = "Owned by the workload and the runtime, not by a mixin."
	noteCompose       = "Compose-based dev containers are not supported."
	noteNoEquivalent  = "No Kit equivalent."
)

// table is sorted by property. Every property of the pinned schema has
// exactly one entry; coverage_test.go enforces both directions.
var table = []Rule{
	{Property: "$schema", Status: Inert, Note: "Carries no behaviour."},
	{Property: "additionalProperties", Note: "Not a real property: the upstream schema lists it among the properties by mistake."},
	{Property: "appPort", Status: Partial, Emits: []string{kit.TypePort}, Apply: transform.AppPort, Note: "A number, `\"port\"` or `\"host:container\"`; the runtime picks host ports, so the host half is dropped. Other strings warn."},
	{Property: "build", Note: noteWorkloadImage},
	{Property: "capAdd", Note: noteNoEquivalent},
	{Property: "containerEnv", Status: Implemented, Emits: []string{fieldArgs}, Apply: transform.ContainerEnv, Note: "One arg per variable, defaulting to its value and exported with `env`, so the installer can override it."},
	{Property: "containerUser", Note: noteRuntime},
	{Property: "context", Note: noteLegacyBuild},
	{Property: "customizations", Note: "Tool-specific settings. " + noteNoEquivalent},
	{Property: "dockerComposeFile", Note: noteCompose},
	{Property: "dockerFile", Note: noteLegacyBuild},
	{Property: "features", Status: Partial, Emits: []string{kit.TypeLifecycle, fieldBuild}, Apply: transform.Features, Note: "Local Features (`./path`) are staged into the mixin and installed as root by an install hook. Other Features warn."},
	{Property: "forwardPorts", Status: Partial, Emits: []string{kit.TypePort}, Apply: transform.ForwardPorts, Note: "Port numbers become `port@1`. `\"host:port\"` entries forward another host's port and warn."},
	{Property: "hostRequirements", Note: "A host minimum is not a workload limit, so it is not mapped to `resources@1` without a runtime spike."},
	{Property: "image", Note: noteWorkloadImage},
	{Property: "init", Note: noteRuntime},
	{Property: "initializeCommand", Note: "Runs on the host, which a Kit must never do."},
	{Property: "mounts", Status: Partial, Emits: []string{kit.TypeVolume}, Apply: transform.Mounts, Note: "Volume and tmpfs mounts become `volume@1`; a volume's source name is dropped. Bind mounts and other options warn."},
	{Property: "name", Status: Implemented, Emits: []string{fieldDisplayName}, Apply: transform.Name, Note: "Falls back to \"Dev Container\"."},
	{Property: "onCreateCommand", Status: Implemented, Emits: []string{kit.TypeLifecycle}, Apply: transform.OnCreateCommand, Note: noteInstallHook},
	{Property: "otherPortsAttributes", Note: noteNoEquivalent},
	{Property: "overrideCommand", Note: noteRuntime},
	{Property: "overrideFeatureInstallOrder", Note: "Features will install in declaration order."},
	{Property: "portsAttributes", Status: Partial, Emits: []string{kit.TypePort}, Apply: transform.PortsAttributes, Note: "`label` names a forwarded port. Other attributes, and range or pattern keys, warn."},
	{Property: "postAttachCommand", Note: "`lifecycle@1` has no per-attach hook."},
	{Property: "postCreateCommand", Status: Implemented, Emits: []string{kit.TypeLifecycle}, Apply: transform.PostCreateCommand, Note: noteInstallHook},
	{Property: "postStartCommand", Status: Implemented, Emits: []string{kit.TypeLifecycle}, Apply: transform.PostStartCommand, Note: "A startup hook, run on every boot as the agent in the workspace."},
	{Property: "privileged", Status: Implemented, Emits: []string{kit.TypePrivileged}, Apply: transform.Privileged, Note: "`true` requests `privileged@1`, with a warning: the host must approve it."},
	{Property: "remoteEnv", Status: Partial, Emits: []string{fieldArgs}, Apply: transform.RemoteEnv, Note: "Merged with `containerEnv`, winning a clash; see README.md. `null` values warn."},
	{Property: "remoteUser", Note: noteRuntime},
	{Property: "runArgs", Note: "Docker CLI arguments. " + noteNoEquivalent},
	{Property: "runServices", Note: noteCompose},
	{Property: "secrets", Note: "Possible later as `credential@1`; needs design."},
	{Property: "securityOpt", Note: noteNoEquivalent},
	{Property: "service", Note: noteCompose},
	{Property: "shutdownAction", Note: noteRuntime},
	{Property: "updateContentCommand", Status: Implemented, Emits: []string{kit.TypeLifecycle}, Apply: transform.UpdateContentCommand, Note: noteInstallHook},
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
