package migration_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func TestLegacyChatDoc_TurnStateFromAnOlderSchemaDoesNotBlockReading(t *testing.T) {
	path := writeLog(t, map[string][]chatDoc{"c1": {
		{ID: "c1", Workspace: "w1"},
		{ID: "c1", Workspace: "w1", ParentID: "f1", Order: 3, Working: true, Ledger: 7},
	}})
	placements := migration.NewLegacyEventPlacements(path, filepath.Join(t.TempDir(), "none.db"))

	chats, unread, err := placements.Chats(context.Background())

	require.NoError(t, err)
	assert.Empty(t, unread)
	assert.Equal(t, []migration.LegacyChat{{ID: "c1", Workspace: "w1", Placement: tree.Placement{ParentID: "f1", Order: 3}}}, chats)
}
