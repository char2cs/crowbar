package semtok_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

const unstyledIndex = 26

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

func remapToken(
	t *testing.T,
	types []string,
	modifiers []string,
	tokenType uint32,
	set uint32,
) (
	mappedType uint32,
	mappedSet uint32,
) {
	t.Helper()
	capabilities, err := json.Marshal(map[string]any{
		"semanticTokensProvider": map[string]any{
			"full":   true,
			"legend": map[string]any{"tokenTypes": types, "tokenModifiers": modifiers},
		},
	})
	require.NoError(t, err)
	tokens, err := json.Marshal(map[string]any{"data": []uint32{0, 0, 1, tokenType, set}})
	require.NoError(t, err)
	remapped, err := semtok.FromCapabilities(capabilities).Remap(tokens)
	require.NoError(t, err)
	var result struct {
		Data []uint32 `json:"data"`
	}
	require.NoError(t, json.Unmarshal(remapped, &result))
	require.Len(t, result.Data, 5)
	return result.Data[3], result.Data[4]
}

func TestLegendMapsEachCanonicalTypeToItsIndex(t *testing.T) {
	for index, name := range canonicalTypes() {
		t.Run(name, func(t *testing.T) {
			got, _ := remapToken(t, canonicalTypes(), nil, uint32(index), 0)
			assert.Equal(t, uint32(index), got)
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
		{serverType: "unknownThing", want: unstyledIndex},
	}
	for _, tc := range cases {
		t.Run(tc.serverType, func(t *testing.T) {
			got, _ := remapToken(t, []string{tc.serverType}, nil, 0, 0)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLegendMapsEachCanonicalModifierToItsBit(t *testing.T) {
	for index, name := range canonicalModifiers() {
		t.Run(name, func(t *testing.T) {
			_, got := remapToken(t, nil, canonicalModifiers(), 0, uint32(1)<<index)
			assert.Equal(t, uint32(1)<<index, got)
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
			_, got := remapToken(t, nil, []string{tc.serverModifier}, 0, 1)
			assert.Equal(t, tc.want, got)
		})
	}
}
