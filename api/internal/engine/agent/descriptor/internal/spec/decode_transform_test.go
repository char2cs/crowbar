package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestDecodeTransform_Decodes(t *testing.T) {
	fields, err := decodeFieldMap(`
mcp_tool: { from: tool_name, pattern: '^mcp__.+?__(?P<v>.+)$' }
tool_kind: { join: [item.type, item.tool] }
spawns_scope: { json: tool_response, path: agent_id }
target: { first_present: [ { from: tool_input.command, pattern: '^edit (?P<v>\S+)' }, tool_input.command ] }
`)
	require.NoError(t, err)

	assert.Equal(t, "shout", mapping.String(map[string]any{"tool_name": "mcp__echo__shout"}, fields["mcp_tool"]))
	assert.Equal(t, "a__b", mapping.String(map[string]any{"tool_name": "mcp__srv__a__b"}, fields["mcp_tool"]))
	assert.False(t, mapping.Present(map[string]any{"tool_name": "Bash"}, fields["mcp_tool"]))
	join := map[string]any{"item": map[string]any{"type": "collabAgentToolCall", "tool": "wait"}}
	assert.Equal(t, "collabAgentToolCall/wait", mapping.String(join, fields["tool_kind"]))
	assert.Equal(t, "a-1", mapping.String(map[string]any{"tool_response": `{"agent_id":"a-1"}`}, fields["spawns_scope"]))
	assert.Equal(t, "a-1", mapping.String(map[string]any{"tool_response": map[string]any{"agent_id": "a-1"}}, fields["spawns_scope"]))
	assert.Empty(t, mapping.String(map[string]any{"tool_response": "not json"}, fields["spawns_scope"]))
	command := func(text string) map[string]any {
		return map[string]any{"tool_input": map[string]any{"command": text}}
	}
	assert.Equal(t, "a.go", mapping.String(command("edit a.go now"), fields["target"]))
	assert.Equal(t, "ls -la", mapping.String(command("ls -la"), fields["target"]))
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

			var glyph *spec.AlternationGlyphError
			require.ErrorAs(t, err, &glyph)
			assert.Equal(t, "tool_name", glyph.Field)
		})
	}
}
