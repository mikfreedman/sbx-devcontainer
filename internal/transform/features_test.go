package transform

import (
	"encoding/json"
	"os"
	"testing"
)

const featureSchemaPath = "../../schemas/devcontainer/devContainerFeature.schema.json"

// TestFeatureKeysMatchTheSchema keeps featureKeys equal to the properties of
// the pinned Feature schema, in both directions.
func TestFeatureKeysMatchTheSchema(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(featureSchemaPath)
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Definitions struct {
			Feature struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"Feature"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	props := schema.Definitions.Feature.Properties
	if len(props) == 0 {
		t.Fatal("no Feature properties found in the schema")
	}
	for p := range props {
		if _, ok := featureKeys[p]; !ok {
			t.Errorf("Feature schema property %q is not classified in featureKeys", p)
		}
	}
	for k := range featureKeys {
		if _, ok := props[k]; !ok {
			t.Errorf("featureKeys classifies %q, which the Feature schema does not have", k)
		}
	}
}

func TestOptionEnvName(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want string }{
		{"version", "VERSION"},
		{"installLint", "INSTALLLINT"},
		{"go-cache.dir", "GO_CACHE_DIR"},
		{"1st", "_ST"},
		{"__private", "_PRIVATE"},
		{"_9lives", "_LIVES"},
		{"a b", "A_B"},
	}
	for _, tt := range tests {
		if got := optionEnvName(tt.in); got != tt.want {
			t.Errorf("optionEnvName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
