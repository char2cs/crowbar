package backup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestWriteRestoreNote(t *testing.T) {
	h := testutil.FixtureHome(t)
	require.NoError(t, os.MkdirAll(dirOf(h), 0o700))

	require.NoError(t, WriteRestoreNote(h))

	raw, err := os.ReadFile(NotePath(h))
	require.NoError(t, err)
	assert.Equal(t, restoreNote, string(raw))
	assert.Equal(t, filepath.Join(h.MigrateDir(), "backups", "README.txt"), NotePath(h))
}

func TestWriteRestoreNote_FailsWithoutTheBackupsDirectory(t *testing.T) {
	require.ErrorContains(t, WriteRestoreNote(testutil.FixtureHome(t)), "migrate: write")
}

func TestRestoreHint(t *testing.T) {
	h := testutil.FixtureHome(t)
	path := filepath.Join(h.MigrateDir(), "backups", "run-1.tar.gz")

	got := RestoreHint(h, path)

	assert.Equal(t, "quit Crowbar; cd "+h.Root()+" && rm -rf state && tar -xzf migrate/backups/run-1.tar.gz", got)
}
