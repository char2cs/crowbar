package archive

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSameInBackup_ComparesTheLiveFilesWithTheBackup(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/kept.db", "unchanged")
	testutil.WriteFile(t, h, "state/moved.db", "before")
	path := filepath.Join(t.TempDir(), "b.tar.gz")
	_, err := Write(path, func(a *Archiver) error {
		if err := a.AddBytes("state/kept.db", []byte("unchanged")); err != nil {
			return err
		}
		return a.AddBytes("state/moved.db", []byte("before"))
	})
	require.NoError(t, err)
	testutil.WriteFile(t, h, "state/moved.db", "after")
	testutil.WriteFile(t, h, "state/new.db", "never backed up")

	same, err := SameInBackup(path, h.Root(), []string{"state/kept.db", "state/moved.db", "state/new.db"})

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"state/kept.db": true, "state/moved.db": false}, same)
}

func TestSameInBackup_ReadsADirectoryBackupForStateAlone(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "same")
	testutil.WriteFile(t, h, "chats/c/prompt-requests/p.json", "journal")
	testutil.WriteFile(t, h, "migrate/backups/20261016T010203.000000000Z/state/a.db", "same")
	backup := filepath.Join(h.MigrateDir(), "backups", "20261016T010203.000000000Z")

	same, err := SameInBackup(backup, h.Root(), []string{"state/a.db", "chats/c/prompt-requests/p.json"})

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"state/a.db": true}, same)
}
