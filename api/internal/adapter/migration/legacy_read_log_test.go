package migration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
)

func TestLegacyReadLog_ReadingLeavesTheLogUntouched(t *testing.T) {
	path := writeLog(t, map[string][]nodeDoc{"f1": {{ID: "f1", Kind: "folder"}}})
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	placements := migration.NewLegacyEventPlacements(filepath.Join(t.TempDir(), "none.db"), path)

	nodes, readErr := placements.Nodes(context.Background())

	require.NoError(t, readErr)
	assert.Len(t, nodes, 1)
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, before, after)
}
