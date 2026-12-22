package migrate_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSameInBackup(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/kept.db", "same")
	testutil.WriteFile(t, h, "state/moved.db", "before")
	testutil.WriteFile(t, h, "migrate/backups/20261016T010203.000000000Z/state/kept.db", "same")
	testutil.WriteFile(t, h, "migrate/backups/20261016T010203.000000000Z/state/moved.db", "earlier")
	backup := filepath.Join(h.MigrateDir(), "backups", "20261016T010203.000000000Z")

	same, err := migrate.SameInBackup(backup, h.Root(), []string{"state/kept.db", "state/moved.db"})

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"state/kept.db": true, "state/moved.db": false}, same)
}
