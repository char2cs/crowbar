package semtok_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	support := supportWithLegend(t, canonicalTypes(), nil)
	for index, name := range canonicalTypes() {
		t.Run(name, func(t *testing.T) {
			data := remapData(t, support, []uint32{0, 0, 1, uint32(index), 0})
			assert.Equal(t, uint32(index), data[3])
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
		{serverType: "unknownThing", want: 26},
	}
	for _, tc := range cases {
		t.Run(tc.serverType, func(t *testing.T) {
			support := supportWithLegend(t, []string{tc.serverType}, nil)
			data := remapData(t, support, []uint32{0, 0, 1, 0, 0})
			assert.Equal(t, tc.want, data[3])
		})
	}
}

func TestLegendMapsEachCanonicalModifierToItsBit(t *testing.T) {
	support := supportWithLegend(t, nil, canonicalModifiers())
	for index := range canonicalModifiers() {
		t.Run(canonicalModifiers()[index], func(t *testing.T) {
			data := remapData(t, support, []uint32{0, 0, 1, 0, 1 << index})
			assert.Equal(t, uint32(1)<<index, data[4])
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
			support := supportWithLegend(t, nil, []string{tc.serverModifier})
			data := remapData(t, support, []uint32{0, 0, 1, 0, 1})
			assert.Equal(t, tc.want, data[4])
		})
	}
}

func supportWithLegend(
	t *testing.T,
	types []string,
	modifiers []string,
) semtok.Support {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"semanticTokensProvider": map[string]any{
			"legend": map[string]any{"tokenTypes": types, "tokenModifiers": modifiers},
			"full":   true,
		},
	})
	require.NoError(t, err)
	return semtok.FromCapabilities(raw)
}
