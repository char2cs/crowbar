//go:build gitBundle

package migration

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

const (
	extensionStore = "extension.db"
	folderStore    = "folder.db"
	storeDir       = "store"
	storedGit      = "SELECT json_object('name', name, 'value', CAST(value AS TEXT)) FROM extension_entries WHERE owner = 'git' AND deleted = 0"
	handoffKept    = "SELECT COUNT(*) FROM migration_records"
	placedIn       = "SELECT f.owner_key FROM placements p JOIN folders f ON f.id = p.folder WHERE p.thread = ?"
)

func InitRepository(
	t *testing.T,
	dir string,
) {
	t.Helper()
	commands := [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=corpus", "-c", "user.email=corpus@example.invalid", "commit", "-q", "--allow-empty", "-m", "first"},
	}
	for _, args := range commands {
		out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
}

func GitStorage(
	t *testing.T,
	h home.Home,
) (
	rows []string,
) {
	t.Helper()
	return probe.Texts(t, probe.StateFile(h.Root(), storeDir, extensionStore), storedGit)
}

func HandoffRecords(
	t *testing.T,
	h home.Home,
) int {
	t.Helper()
	return probe.Count(t, probe.StateFile(h.Root(), storeDir, extensionStore), handoffKept)
}

func ThreadFolder(
	t *testing.T,
	h home.Home,
	threadID string,
) string {
	t.Helper()
	db := probe.OpenRead(t, probe.StateFile(h.Root(), storeDir, folderStore))
	var key string
	require.NoError(t, db.QueryRowContext(t.Context(), placedIn, threadID).Scan(&key))
	return key
}
