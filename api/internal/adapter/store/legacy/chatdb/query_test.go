package chatdb_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fixture "github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func dirListing(
	t *testing.T,
	dir string,
) (
	out map[string][]byte,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	out = map[string][]byte{}
	for _, e := range entries {
		blob, err := os.ReadFile(filepath.Join(dir, e.Name()))
		require.NoError(t, err)
		out[e.Name()] = blob
	}
	return out
}

func TestOpenLegacy_ReadsWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, chatdb.RunnerDB)
	w := fixture.Writable(t, path, chatdb.PlacementsDDL)
	_, err := w.ExecContext(t.Context(), "INSERT INTO agent_chat_placements (chat_id, provider_id) VALUES ('c1', 'claude')")
	require.NoError(t, err)
	require.NoError(t, w.Close())
	before := dirListing(t, dir)
	require.NotContains(t, before, chatdb.RunnerDB+"-wal", "the writer checkpointed on close")

	db, ok, err := sqlite.OpenReadOnly(path)
	require.NoError(t, err)
	require.True(t, ok)
	var provider string
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT provider_id FROM agent_chat_placements").Scan(&provider))
	_, writeErr := db.ExecContext(t.Context(), "DELETE FROM agent_chat_placements")
	require.NoError(t, db.Close())

	assert.Equal(t, "claude", provider)
	require.Error(t, writeErr, "a legacy database is opened read-only")
	assert.Equal(t, before, dirListing(t, dir), "reading created, removed or changed no file")
}

func TestOpenLegacy_ReadsRowsStillInTheWAL(t *testing.T) {
	path := filepath.Join(t.TempDir(), chatdb.RunnerDB)
	w := fixture.Writable(t, path, chatdb.PlacementsDDL)
	t.Cleanup(func() { require.NoError(t, w.Close()) })
	_, err := w.ExecContext(t.Context(), "PRAGMA wal_autocheckpoint=0")
	require.NoError(t, err)
	_, err = w.ExecContext(t.Context(), "INSERT INTO agent_chat_placements (chat_id, provider_id) VALUES ('c1', 'codex')")
	require.NoError(t, err)
	wal, err := os.Stat(path + "-wal")
	require.NoError(t, err)
	require.Positive(t, wal.Size(), "the row must still be in the WAL for this test to mean anything")

	db, ok, err := sqlite.OpenReadOnly(path)
	require.NoError(t, err)
	require.True(t, ok)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	var provider string
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT provider_id FROM agent_chat_placements").Scan(&provider))
	assert.Equal(t, "codex", provider)
}

func TestOpenLegacy_AMissingFileIsEmptyAndStaysMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), chatdb.RunnerDB)

	db, ok, err := sqlite.OpenReadOnly(path)

	require.NoError(t, err)
	assert.False(t, ok)
	assert.Nil(t, db)
	assert.NoFileExists(t, path)
}
