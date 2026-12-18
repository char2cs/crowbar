package eventlog_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/placementsfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	placementspkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
)

func TestLegacyReadLog_ReadingLeavesTheLogUntouched(t *testing.T) {
	path := placementsfix.WriteLog(t, map[string][]node.Tree{"p1": {{ProjectID: "p1", Nodes: map[string]node.Node{"f1": {ID: "f1", Kind: node.KindFolder}}}}})
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	placements := placementspkg.NewEvent(filepath.Join(t.TempDir(), "none.db"), path)

	nodes, readErr := placements.Nodes(context.Background())

	require.NoError(t, readErr)
	assert.Len(t, nodes, 1)
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, before, after)
}
