// Package kit models the Kit v3 mixin descriptor this project generates and
// renders it as deterministic YAML. Validation is not done here: it belongs
// to the upstream spec module and the stock Kit frontend.
package kit

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// The capability types this project emits.
const (
	TypeLifecycle  = "com.docker.sandbox/lifecycle@1"
	TypePort       = "com.docker.sandbox/port@1"
	TypePrivileged = "com.docker.sandbox/privileged@1"
	TypeVolume     = "com.docker.sandbox/volume@1"
)

// Descriptor is a Kit v3 descriptor of kind mixin.
type Descriptor struct {
	DisplayName  string
	Args         map[string]Arg
	Capabilities []Capability
	// Build is the inline Dockerfile recipe for the mixin's content.
	Build string
}

// Arg is an installer-supplied value. Env opts it into the container
// environment.
type Arg struct {
	Default *string `yaml:"default,omitempty"`
	Env     string  `yaml:"env,omitempty"`
}

// Capability is one typed capability request. Config must encode as YAML;
// maps render with sorted keys.
type Capability struct {
	Type        string `yaml:"type"`
	Description string `yaml:"description,omitempty"`
	Config      any    `yaml:"config,omitempty"`
}

// Port is the config of a port@1 request.
type Port struct {
	Name      string `yaml:"name,omitempty"`
	Container int    `yaml:"container"`
}

// Volume is the config of a volume@1 request.
type Volume struct {
	Path  string `yaml:"path"`
	Tmpfs bool   `yaml:"tmpfs,omitempty"`
}

// Lifecycle is the config of the lifecycle@1 request.
type Lifecycle struct {
	Install []Hook `yaml:"install,omitempty"`
	Startup []Hook `yaml:"startup,omitempty"`
}

// Hook is one install or startup hook. Command is an exec argv.
type Hook struct {
	Command     []string `yaml:"command"`
	User        string   `yaml:"user,omitempty"`
	Env         []string `yaml:"env,omitempty"`
	Description string   `yaml:"description,omitempty"`
}

// document is the rendered field order.
type document struct {
	SchemaVersion string         `yaml:"schemaVersion"`
	DisplayName   string         `yaml:"displayName,omitempty"`
	Kind          string         `yaml:"kind"`
	Args          map[string]Arg `yaml:"args,omitempty"`
	Capabilities  []Capability   `yaml:"capabilities,omitempty"`
	Build         string         `yaml:"build,omitempty"`
}

// Render returns the descriptor as YAML. The output depends only on the
// descriptor's content, so it is stable across runs.
func (d *Descriptor) Render() ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(document{
		SchemaVersion: "3",
		DisplayName:   d.DisplayName,
		Kind:          "mixin",
		Args:          d.Args,
		Capabilities:  d.Capabilities,
		Build:         d.Build,
	}); err != nil {
		return nil, fmt.Errorf("render kit descriptor: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("render kit descriptor: %w", err)
	}
	return buf.Bytes(), nil
}
