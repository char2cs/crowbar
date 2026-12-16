package migration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLegacyReadLog_ReadingLeavesTheLogUntouched(t *testing.T) {
	path := writeLog(t, map[string][]legacyTree{"p1": {{ProjectID: "p1", Nodes: map[string]legacyNode{"f1": {ID: "f1", Kind: legacyNodeKindFolder}}}}})
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	placements := NewLegacyEventPlacements(filepath.Join(t.TempDir(), "none.db"), path)

	nodes, readErr := placements.Nodes(context.Background())

	require.NoError(t, readErr)
	assert.Len(t, nodes, 1)
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, before, after)
}
