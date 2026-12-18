package capability_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/capability"
)

func TestClient_DeclaresEditorCapabilities(t *testing.T) {
	declared := capability.Client()["textDocument"].(map[string]any)

	for _, feature := range []string{
		"hover", "completion", "signatureHelp", "documentSymbol", "codeAction", "codeLens",
		"formatting", "rename", "references", "definition", "semanticTokens",
	} {
		assert.Contains(t, declared, feature)
	}
}

func TestFromInitialize(t *testing.T) {
	tests := []struct {
		name         string
		result       string
		wantCommands []string
		wantErr      bool
	}{
		{name: "commands are recorded", result: `{"capabilities":{"executeCommandProvider":{"commands":["a.run","b.run"]}}}`, wantCommands: []string{"a.run", "b.run"}},
		{name: "an odd executeCommandProvider offers no commands", result: `{"capabilities":{"executeCommandProvider":"yes"}}`},
		{name: "no capabilities offers no commands", result: `{}`},
		{name: "an undecodable result is refused", result: `[]`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			features, err := capability.FromInitialize(json.RawMessage(tt.result))

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Len(t, features.Commands, len(tt.wantCommands))
			for _, command := range tt.wantCommands {
				assert.True(t, features.Commands[command])
			}
		})
	}
}
