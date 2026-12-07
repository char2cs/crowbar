package convert_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
)

func TestWorkspaceEditFromResultDecodesChanges(t *testing.T) {
	raw := json.RawMessage(`{"changes":{"file:///p/a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":3}},"newText":"pkg"}]}}`)
	we, err := convert.WorkspaceEditFromResult(raw)
	require.NoError(t, err)
	edits, ok := we.Changes["/p/a.go"]
	require.True(t, ok)
	require.Len(t, edits, 1)
	assert.Equal(t, "pkg", edits[0].NewText)
}

func TestWorkspaceEditFromResultRejectsMalformedChanges(t *testing.T) {
	_, err := convert.WorkspaceEditFromResult(json.RawMessage(`{"changes":123}`))
	assert.Error(t, err)
}

func TestRelWorkspaceEditMakesEveryPathWorktreeRelative(t *testing.T) {
	raw := json.RawMessage(`{"changes":{"file:///w/a.go":[]},"documentChanges":[{"textDocument":{"uri":"file:///w/pkg/b.go"}}]}`)
	got := convert.RelWorkspaceEdit("/w", raw)
	assert.JSONEq(t, `{"changes":{"a.go":[]},"documentChanges":[{"textDocument":{"uri":"pkg/b.go"}}]}`, string(got))
}

func TestRelWorkspaceEditPassesThroughWhatDoesNotDecode(t *testing.T) {
	raw := json.RawMessage(`[1,2]`)
	assert.Equal(t, string(raw), string(convert.RelWorkspaceEdit("/w", raw)))
}
