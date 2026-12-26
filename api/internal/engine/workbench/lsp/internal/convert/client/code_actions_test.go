package client_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/client"
)

func TestCodeActionsKeepsOnlyWhatTheEditorCanDo(t *testing.T) {
	raw := json.RawMessage(`[
		{"title":"Tidy","command":"gopls.tidy","arguments":[]},
		{"title":"Client","command":"editor.action.x"},
		{"title":"Edit+client","edit":{"changes":{"file:///w/a.go":[]}},"command":{"title":"t","command":"editor.action.x"}},
		{"title":"Edit+server","edit":{"changes":{}},"command":{"title":"t","command":"gopls.tidy"}},
		{"title":"Nothing"}
	]`)
	got := client.CodeActions("/w", raw, runsOnly("gopls.tidy"))
	assert.JSONEq(t, `[
		{"title":"Tidy","command":"gopls.tidy","arguments":[]},
		{"title":"Edit+client","edit":{"changes":{"a.go":[]}}},
		{"title":"Edit+server","edit":{"changes":{}},"command":{"title":"t","command":"gopls.tidy"}}
	]`, string(got))
}

func TestCodeActionsPassesThroughWhatDoesNotDecode(t *testing.T) {
	raw := json.RawMessage(`{"title":"not a list"}`)
	assert.Equal(t, string(raw), string(client.CodeActions("/w", raw, runsOnly())))
}
