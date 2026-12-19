package source

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func writeLegacyChats(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), place.StoreDirMode))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		"CREATE TABLE agent_chats_read (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO agent_chats_read VALUES ('c1', '{"id":"c1","title":"Hello"}')`).Error)
	require.NoError(t, viewdb.Close(db))
}

func TestLegacyFolderChats_AHomeWithoutAChatStoreHoldsNothing(t *testing.T) {
	h := testutil.FixtureHome(t)

	chats, err := NewFolderChats().Chats(t.Context(), h)

	require.NoError(t, err)
	assert.Empty(t, chats)
	assert.NoFileExists(t, filepath.Join(h.Store(), chatStoreFile))
}

func TestLegacyFolderChats_ReadsTheChatsOfTheLegacyStore(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeLegacyChats(t, filepath.Join(h.Store(), chatStoreFile))

	chats, err := NewFolderChats().Chats(t.Context(), h)

	require.NoError(t, err)
	require.Len(t, chats, 1)
	assert.Equal(t, "c1", chats[0].ID)
	assert.Equal(t, "Hello", chats[0].Title)
}

func TestLegacyFolderChats_KeepsWhatItReadAfterTheStoreIsGone(t *testing.T) {
	h := testutil.FixtureHome(t)
	path := filepath.Join(h.Store(), chatStoreFile)
	writeLegacyChats(t, path)
	source := NewFolderChats()
	first, err := source.Chats(t.Context(), h)
	require.NoError(t, err)
	require.NoError(t, os.Remove(path))

	second, err := source.Chats(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, first, second)
}

func TestLegacyFolderChats_ARowThatDoesNotDecodeFailsNamingIt(t *testing.T) {
	h := testutil.FixtureHome(t)
	path := filepath.Join(h.Store(), chatStoreFile)
	writeLegacyChats(t, path)
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	require.NoError(t, db.Exec(`UPDATE agent_chats_read SET data = 'nope'`).Error)
	require.NoError(t, viewdb.Close(db))

	_, err = NewFolderChats().Chats(t.Context(), h)

	require.ErrorContains(t, err, "row c1")
}
