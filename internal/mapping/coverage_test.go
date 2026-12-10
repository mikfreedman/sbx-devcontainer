package mapping

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/docker/sandbox-kit-spec/v3/spec"
)

// schemaPath is the vendored dev container schema, pinned in PLAN.md §7.1.
const schemaPath = "../../schemas/devcontainer/devContainer.base.schema.json"

// TestEverySchemaPropertyHasARule fails when the pinned schema gains a
// top-level property the table does not classify. In the upstream-bump job
// that means "new devcontainer property to classify".
func TestEverySchemaPropertyHasARule(t *testing.T) {
	t.Parallel()
	for _, prop := range schemaProperties(t) {
		if _, ok := lookup(prop); !ok {
			t.Errorf("schema property %q has no rule in the mapping table", prop)
		}
	}
}

// TestEveryRuleIsInTheSchema fails when a rule names a property the pinned
// schema lacks, for instance after a typo or an upstream removal.
func TestEveryRuleIsInTheSchema(t *testing.T) {
	t.Parallel()
	props := schemaProperties(t)
	for _, r := range Rules() {
		if !slices.Contains(props, r.Property) {
			t.Errorf("rule %q names a property the schema does not have", r.Property)
		}
	}
}

func TestRulesAreSortedAndUnique(t *testing.T) {
	t.Parallel()
	rules := Rules()
	for i := 1; i < len(rules); i++ {
		if rules[i-1].Property >= rules[i].Property {
			t.Errorf("rule %q is out of order or repeated after %q", rules[i].Property, rules[i-1].Property)
		}
	}
}

func TestEveryRuleHasANote(t *testing.T) {
	t.Parallel()
	for _, r := range Rules() {
		if r.Note == "" || !strings.HasSuffix(r.Note, ".") || strings.Contains(r.Note, "\n") {
			t.Errorf("rule %q needs a one-line note ending in a full stop, got %q", r.Property, r.Note)
		}
	}
}

// schemaProperties lists every property a devcontainer.json may set at the
// top level: the properties of the root schema and of every definition it
// reaches through $ref, allOf, oneOf and anyOf, without descending into the
// properties themselves.
func schemaProperties(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	collectProperties(t, root, root, found, map[string]bool{})
	props := make([]string, 0, len(found))
	for p := range found {
		props = append(props, p)
	}
	sort.Strings(props)
	if len(props) == 0 {
		t.Fatal("no properties found in the schema")
	}
	return props
}

func collectProperties(t *testing.T, root, node map[string]any, found, seenRefs map[string]bool) {
	t.Helper()
	if ref, ok := node["$ref"].(string); ok && !seenRefs[ref] {
		seenRefs[ref] = true
		name, ok := strings.CutPrefix(ref, "#/definitions/")
		if !ok {
			t.Fatalf("unsupported $ref %q", ref)
		}
		defs, ok := root["definitions"].(map[string]any)
		if !ok {
			t.Fatal("schema has no definitions")
		}
		def, ok := defs[name].(map[string]any)
		if !ok {
			t.Fatalf("$ref %q does not resolve", ref)
		}
		collectProperties(t, root, def, found, seenRefs)
	}
	if props, ok := node["properties"].(map[string]any); ok {
		for p := range props {
			found[p] = true
		}
	}
	for _, key := range []string{"allOf", "oneOf", "anyOf"} {
		subs, ok := node[key].([]any)
		if !ok {
			continue
		}
		for _, s := range subs {
			if sub, ok := s.(map[string]any); ok {
				collectProperties(t, root, sub, found, seenRefs)
			}
		}
	}
}

// TestAllUnimplementedGoldenCoversTheTable keeps the all-unimplemented golden
// case honest: it must set every property the table warns about.
func TestAllUnimplementedGoldenCoversTheTable(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(goldenDir + "/all-unimplemented/devcontainer.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(src, &doc); err != nil {
		t.Fatal(err)
	}
	for _, r := range Rules() {
		if _, ok := doc[r.Property]; ok != (r.Status == Unimplemented) {
			t.Errorf("all-unimplemented sets %q: %v, but the rule's status is %s", r.Property, ok, r.Status)
		}
	}
}

// TestEmitsAreKnown checks every rule's Emits against the pinned spec
// module: capability types it knows, or descriptor fields this project
// writes. A rule translates exactly when it emits something.
func TestEmitsAreKnown(t *testing.T) {
	t.Parallel()
	known := spec.KnownCapabilities()
	fields := []string{fieldArgs, fieldBuild, fieldDisplayName}
	for _, r := range Rules() {
		translates := r.Status == Implemented || r.Status == Partial
		if translates != (r.Apply != nil) || translates != (len(r.Emits) > 0) {
			t.Errorf("rule %q: status %s, Apply set %v, Emits %v disagree", r.Property, r.Status, r.Apply != nil, r.Emits)
		}
		for _, e := range r.Emits {
			if !slices.Contains(known, e) && !slices.Contains(fields, e) {
				t.Errorf("rule %q emits %q, which the spec module does not know", r.Property, e)
			}
		}
	}
}
