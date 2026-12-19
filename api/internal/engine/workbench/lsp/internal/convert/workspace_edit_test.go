package convert_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
)

func TestWorkspaceEditFromLSPKeysChangesByPath(t *testing.T) {
	raw := convert.LSPWorkspaceEdit{
		Changes: map[string][]convert.LSPTextEdit{
			"file:///project/main.go": {
				{
					Range: convert.LSPRange{
						Start: convert.LSPPosition{Line: 0, Character: 0},
						End:   convert.LSPPosition{Line: 0, Character: 3},
					},
					NewText: "pkg",
				},
			},
		},
	}
	we := convert.WorkspaceEditFromLSP(raw)
	edits, ok := we.Changes["/project/main.go"]
	require.True(t, ok)
	require.Len(t, edits, 1)
	assert.Equal(t, "pkg", edits[0].NewText)
	assert.Equal(t, span.Position{Line: 0, Character: 0}, edits[0].Range.Start)
}

func TestWorkspaceEditFromLSPHasNoChangesWhenEmpty(t *testing.T) {
	cases := []convert.LSPWorkspaceEdit{{}, {Changes: nil}}
	for _, raw := range cases {
		assert.Empty(t, convert.WorkspaceEditFromLSP(raw).Changes)
	}
}
