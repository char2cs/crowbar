package inbound_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func TestWorkspaceEditFromLSPKeysChangesByPath(t *testing.T) {
	raw := wire.WorkspaceEdit{
		Changes: map[string][]wire.TextEdit{
			"file:///project/main.go": {
				{
					Range: wire.Range{
						Start: wire.Position{Line: 0, Character: 0},
						End:   wire.Position{Line: 0, Character: 3},
					},
					NewText: "pkg",
				},
			},
		},
	}
	we := inbound.WorkspaceEditFromLSP(raw)
	edits, ok := we.Changes["/project/main.go"]
	require.True(t, ok)
	require.Len(t, edits, 1)
	assert.Equal(t, "pkg", edits[0].NewText)
	assert.Equal(t, span.Position{Line: 0, Character: 0}, edits[0].Range.Start)
}

func TestWorkspaceEditFromLSPHasNoChangesWhenEmpty(t *testing.T) {
	cases := []wire.WorkspaceEdit{{}, {Changes: nil}}
	for _, raw := range cases {
		assert.Empty(t, inbound.WorkspaceEditFromLSP(raw).Changes)
	}
}
