package inbound_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
)

func TestPositionFromLSPKeepsZeroBasedCoordinates(t *testing.T) {
	cases := []struct {
		name      string
		line      int
		character int
	}{
		{name: "origin", line: 0, character: 0},
		{name: "mid file", line: 5, character: 12},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := inbound.PositionFromLSP(tc.line, tc.character)
			assert.Equal(t, span.Position{Line: tc.line, Character: tc.character}, got)
		})
	}
}
