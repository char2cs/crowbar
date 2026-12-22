package convert_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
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
	p := convert.TextDocumentPositionParams("/p/main.go", span.Position{Line: 3, Character: 7})

	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])

	pos := objectAt(t, p, "position")
	assert.Equal(t, 3, pos["line"])
	assert.Equal(t, 7, pos["character"])
}

func TestReferenceParamsIncludesDeclaration(t *testing.T) {
	p := convert.ReferenceParams("/p/main.go", span.Position{Line: 1, Character: 2})

	assert.Equal(t, true, objectAt(t, p, "context")["includeDeclaration"])
}

func TestRenameParams(t *testing.T) {
	p := convert.RenameParams("/p/main.go", span.Position{Line: 1, Character: 2}, "Renamed")

	assert.Equal(t, "Renamed", p["newName"])
	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])
}

func TestDocumentSymbolParams(t *testing.T) {
	p := convert.DocumentSymbolParams("/p/main.go")
	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])
}
