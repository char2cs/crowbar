package outbound_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/outbound"
)

func objectAt(
	t *testing.T,
	values map[string]any,
	key string,
) map[string]any {
	t.Helper()
	object, ok := values[key].(map[string]any)
	require.True(t, ok, key)
	return object
}

func TestTextDocumentPositionParams(t *testing.T) {
	p := outbound.TextDocumentPositionParams("/p/main.go", span.Position{Line: 3, Character: 7})

	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])

	pos := objectAt(t, p, "position")
	assert.Equal(t, 3, pos["line"])
	assert.Equal(t, 7, pos["character"])
}

func TestReferenceParamsIncludesDeclaration(t *testing.T) {
	p := outbound.ReferenceParams("/p/main.go", span.Position{Line: 1, Character: 2})

	assert.Equal(t, true, objectAt(t, p, "context")["includeDeclaration"])
}

func TestRenameParams(t *testing.T) {
	p := outbound.RenameParams("/p/main.go", span.Position{Line: 1, Character: 2}, "Renamed")

	assert.Equal(t, "Renamed", p["newName"])
	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])
}

func TestCodeActionParamsCarryTheRangeAndDiagnostics(t *testing.T) {
	rng := span.Range{
		Start: span.Position{Line: 1, Character: 0},
		End:   span.Position{Line: 2, Character: 5},
	}
	p := outbound.CodeActionParams("/p/main.go", rng, nil)

	r := objectAt(t, p, "range")
	assert.Equal(t, 1, objectAt(t, r, "start")["line"])
	assert.Equal(t, 5, objectAt(t, r, "end")["character"])
	assert.Contains(t, objectAt(t, p, "context"), "diagnostics")
}

func TestDocumentSymbolParams(t *testing.T) {
	p := outbound.DocumentSymbolParams("/p/main.go")
	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])
}

func TestExecuteCommandParamsOmitNullArguments(t *testing.T) {
	cases := []struct {
		name      string
		arguments json.RawMessage
		wantArgs  bool
	}{
		{name: "no arguments", arguments: nil, wantArgs: false},
		{name: "null arguments", arguments: json.RawMessage(`null`), wantArgs: false},
		{name: "arguments", arguments: json.RawMessage(`[1]`), wantArgs: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			params := outbound.ExecuteCommandParams("gopls.tidy", tc.arguments)
			assert.Equal(t, "gopls.tidy", params["command"])
			_, hasArgs := params["arguments"]
			assert.Equal(t, tc.wantArgs, hasArgs)
		})
	}
}
