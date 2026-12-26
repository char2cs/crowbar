package capability_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/capability"
)

func TestClient_DeclaresEditorCapabilities(t *testing.T) {
	declared, ok := capability.Client()["textDocument"].(map[string]any)
	require.True(t, ok)

	for _, feature := range []string{
		"hover", "completion", "signatureHelp", "documentSymbol", "codeAction", "codeLens",
		"formatting", "rename", "references", "definition", "semanticTokens",
	} {
		assert.Contains(t, declared, feature)
	}
}

func TestFromInitialize_RecordsTheOfferedCommands(t *testing.T) {
	tests := []struct {
		name         string
		result       string
		wantCommands []string
	}{
		{name: "commands are recorded", result: `{"capabilities":{"executeCommandProvider":{"commands":["a.run","b.run"]}}}`, wantCommands: []string{"a.run", "b.run"}},
		{name: "an odd executeCommandProvider offers no commands", result: `{"capabilities":{"executeCommandProvider":"yes"}}`},
		{name: "no capabilities offers no commands", result: `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			features, err := capability.FromInitialize(json.RawMessage(tt.result))

			require.NoError(t, err)
			requireCommands(t, features, tt.wantCommands)
		})
	}
}

func TestFromInitialize_RefusesAnUndecodableResult(t *testing.T) {
	_, err := capability.FromInitialize(json.RawMessage(`[]`))

	require.Error(t, err)
}

func requireCommands(
	t *testing.T,
	features capability.Features,
	want []string,
) {
	t.Helper()
	assert.Len(t, features.Commands, len(want))
	for _, command := range want {
		assert.True(t, features.Commands[command])
	}
}
