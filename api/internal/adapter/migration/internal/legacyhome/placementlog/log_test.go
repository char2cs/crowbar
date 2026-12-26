package placementlog_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome/placementlog"
)

func TestLegacyLog_AMissingLogReadsAsEmpty(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.db")
	placements := placementlog.NewEvent(missing, missing)

	chats, unread, chatErr := placements.Chats(context.Background())
	nodes, nodeErr := placements.Nodes(context.Background())
	folders, folderErr := placements.Folders(context.Background())

	require.NoError(t, chatErr)
	require.NoError(t, nodeErr)
	require.NoError(t, folderErr)
	assert.Empty(t, chats)
	assert.Empty(t, unread)
	assert.Empty(t, nodes)
	assert.Empty(t, folders)
}

func TestLegacyLog_AnUnreadableLogFails(t *testing.T) {
	dir := t.TempDir()
	placements := placementlog.NewEvent(dir, dir)

	_, _, err := placements.Chats(context.Background())

	require.Error(t, err)
}
