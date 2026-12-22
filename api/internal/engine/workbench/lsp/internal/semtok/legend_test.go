package semtok_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

func canonicalTypes() []string {
	return []string{
		"namespace", "type", "class", "enum", "interface", "struct", "typeParameter",
		"parameter", "variable", "property", "enumMember", "event", "function",
		"method", "macro", "keyword", "modifier", "comment", "string", "number",
		"regexp", "operator", "decorator", "label", "tag", "attribute",
	}
}

func canonicalModifiers() []string {
	return []string{
		"readonly", "declaration", "definition", "static", "deprecated", "abstract",
		"async", "modification", "documentation", "defaultLibrary",
	}
}

func TestLegendMapsEachCanonicalTypeToItsIndex(t *testing.T) {
	table := semtok.TypeTable(canonicalTypes())
	for index, name := range canonicalTypes() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, uint32(index), table[index])
		})
	}
}

func TestLegendFoldsServerAliasesIntoCanonicalTypes(t *testing.T) {
	cases := []struct {
		serverType string
		want       uint32
	}{
		{serverType: "builtinType", want: 1},
		{serverType: "boolean", want: 15},
		{serverType: "lifetime", want: 6},
		{serverType: "unknownThing", want: semtok.Unstyled},
	}
	for _, tc := range cases {
		t.Run(tc.serverType, func(t *testing.T) {
			assert.Equal(t, []uint32{tc.want}, semtok.TypeTable([]string{tc.serverType}))
		})
	}
}

func TestLegendMapsEachCanonicalModifierToItsBit(t *testing.T) {
	table := semtok.ModifierTable(canonicalModifiers())
	for index, name := range canonicalModifiers() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, uint32(1)<<index, table[index])
		})
	}
}

func TestLegendFoldsModifierAliases(t *testing.T) {
	cases := []struct {
		serverModifier string
		want           uint32
	}{
		{serverModifier: "constant", want: 1 << 0},
		{serverModifier: "library", want: 1 << 9},
	}
	for _, tc := range cases {
		t.Run(tc.serverModifier, func(t *testing.T) {
			assert.Equal(t, []uint32{tc.want}, semtok.ModifierTable([]string{tc.serverModifier}))
		})
	}
}
