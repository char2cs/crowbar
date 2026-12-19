package convert_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
)

func TestLocationsFromLSPConvertsEachLocation(t *testing.T) {
	raw := []convert.LSPLocation{
		{
			URI: "file:///project/a.go",
			Range: convert.LSPRange{
				Start: convert.LSPPosition{Line: 1, Character: 0},
				End:   convert.LSPPosition{Line: 1, Character: 5},
			},
		},
		{
			URI: "file:///project/b.go",
			Range: convert.LSPRange{
				Start: convert.LSPPosition{Line: 10, Character: 2},
				End:   convert.LSPPosition{Line: 10, Character: 8},
			},
		},
	}
	locs := convert.LocationsFromLSP(raw)
	require.Len(t, locs, 2)
	assert.Equal(t, "/project/a.go", locs[0].FilePath)
	assert.Equal(t, span.Position{Line: 1, Character: 0}, locs[0].Range.Start)
	assert.Equal(t, "/project/b.go", locs[1].FilePath)
	assert.Equal(t, span.Position{Line: 10, Character: 2}, locs[1].Range.Start)
}

func TestLocationsFromLSPReturnsNilWithoutLocations(t *testing.T) {
	assert.Nil(t, convert.LocationsFromLSP(nil))
	assert.Nil(t, convert.LocationsFromLSP([]convert.LSPLocation{}))
}
