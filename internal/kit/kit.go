// Package kit models the Kit v3 mixin descriptor this project generates and
// renders it as deterministic YAML. Validation is not done here: it belongs
// to the upstream spec module and the stock Kit frontend.
package kit

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Descriptor is a Kit v3 descriptor of kind mixin.
type Descriptor struct {
	DisplayName  string
	Args         map[string]Arg
	Capabilities []Capability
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
	Type   string `yaml:"type"`
	Config any    `yaml:"config,omitempty"`
}

// document is the rendered field order.
type document struct {
	SchemaVersion string         `yaml:"schemaVersion"`
	DisplayName   string         `yaml:"displayName,omitempty"`
	Kind          string         `yaml:"kind"`
	Args          map[string]Arg `yaml:"args,omitempty"`
	Capabilities  []Capability   `yaml:"capabilities,omitempty"`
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
	}); err != nil {
		return nil, fmt.Errorf("render kit descriptor: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("render kit descriptor: %w", err)
	}
	return buf.Bytes(), nil
}
