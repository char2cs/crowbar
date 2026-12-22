package decode_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
)

func TestDecodeTransform_Decodes(t *testing.T) {
	fields, err := decodeFieldMap(`
mcp_tool: { from: tool_name, pattern: '^mcp__.+?__(?P<v>.+)$' }
tool_kind: { join: [item.type, item.tool] }
spawns_scope: { json: tool_response, path: agent_id }
target: { first_present: [ { from: tool_input.command, pattern: '^edit (?P<v>\S+)' }, tool_input.command ] }
`)
	require.NoError(t, err)

	mcpTool, err := expr.Pattern("tool_name", `^mcp__.+?__(?P<v>.+)$`)
	require.NoError(t, err)
	edit, err := expr.Pattern("tool_input.command", `^edit (?P<v>\S+)`)
	require.NoError(t, err)
	assert.Equal(t, expr.Expr{mcpTool}, fields["mcp_tool"])
	assert.Equal(t, expr.Expr{expr.Join("item.type", "item.tool")}, fields["tool_kind"])
	assert.Equal(t, expr.Expr{expr.Decoded("tool_response", "agent_id")}, fields["spawns_scope"])
	assert.Equal(t, expr.Expr{edit, expr.Path("tool_input.command")}, fields["target"])
}

func TestDecodeTransform_Rejects(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"pattern without group v", "tool_name: { from: x, pattern: '^mcp__(.+)$' }"},
		{"invalid pattern syntax", "tool_name: { from: x, pattern: '^mcp__(?P<v>.+' }"},
		{"transform item without group v", "tool_name: { first_present: [ { from: x, pattern: '^edit (.+)' }, x ] }"},
		{"pattern from not a scalar", "tool_name: { from: [x], pattern: '(?P<v>.)' }"},
		{"pattern not a scalar", "tool_name: { from: x, pattern: [a] }"},
		{"json without a path", "x: { json: a }"},
		{"json with extra keys", "x: { json: a, path: b, extra: c }"},
		{"json not a scalar", "x: { json: [a], path: b }"},
		{"json path not a scalar", "x: { json: a, path: [b] }"},
		{"empty join", "x: { join: [] }"},
		{"join not a list", "x: { join: {a: b} }"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeFieldMap(testCase.document)

			assert.Error(t, err)
		})
	}
}

func TestDecodeTransform_RejectsTheAlternationGlyph(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"pattern source", `tool_name: { from: "a || b", pattern: '(?P<v>x)' }`},
		{"join", `tool_name: { join: ["a || b"] }`},
		{"json source", `tool_name: { json: "a || b", path: c }`},
		{"json selector", `tool_name: { json: a, path: "b || c" }`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeFieldMap(testCase.document)

			var glyph *decode.AlternationGlyphError
			require.ErrorAs(t, err, &glyph)
			assert.Equal(t, "tool_name", glyph.Field)
		})
	}
}
