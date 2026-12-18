package chat_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/placementsfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	placementspkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
)

func TestLegacyChatDoc_TurnStateFromAnOlderSchemaDoesNotBlockReading(t *testing.T) {
	path := placementsfix.WriteLog(t, map[string][]placementsfix.ChatDoc{"c1": {
		{ID: "c1", Workspace: "w1"},
		{ID: "c1", Workspace: "w1", ParentID: "f1", Order: 3, Working: true, Ledger: 7},
	}})
	placements := placementspkg.NewEvent(path, filepath.Join(t.TempDir(), "none.db"))

	chats, unread, err := placements.Chats(context.Background())

	require.NoError(t, err)
	assert.Empty(t, unread)
	assert.Equal(t, []chat.Chat{{ID: "c1", Workspace: "w1", Placement: node.Placement{ParentID: "f1", Order: 3}}}, chats)
}
