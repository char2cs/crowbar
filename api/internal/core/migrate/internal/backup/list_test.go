package backup

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestCleanPartial_RemovesOnlyPartials(t *testing.T) {
	t.Run("keeps finished backups", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "migrate/backups/crashed.partial/state/events/a.db", "half")
		testutil.WriteFile(t, h, "migrate/backups/torn.tar.gz.partial", "half")
		testutil.WriteFile(t, h, "migrate/backups/done/state/view.db", "whole")
		testutil.WriteFile(t, h, "migrate/backups/whole.tar.gz", "whole")

		require.NoError(t, CleanPartial(h))

		assert.NoDirExists(t, filepath.Join(h.MigrateDir(), "backups", "crashed.partial"))
		assert.NoFileExists(t, filepath.Join(h.MigrateDir(), "backups", "torn.tar.gz.partial"))
		assert.FileExists(t, filepath.Join(h.MigrateDir(), "backups", "done", "state", "view.db"))
		assert.FileExists(t, filepath.Join(h.MigrateDir(), "backups", "whole.tar.gz"))
	})

	t.Run("no migrate directory is not an error and creates nothing", func(t *testing.T) {
		h := testutil.FixtureHome(t)

		require.NoError(t, CleanPartial(h))

		assert.NoDirExists(t, h.MigrateDir())
	})

	t.Run("an empty backups directory is left alone", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		require.NoError(t, os.MkdirAll(filepath.Join(h.MigrateDir(), "backups"), 0o700))

		require.NoError(t, CleanPartial(h))

		assert.DirExists(t, filepath.Join(h.MigrateDir(), "backups"))
	})
}

func TestList_ReturnsTheRunBackupsOldestFirstAndIgnoresTheRest(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "migrate/backups/20261017T010203.000000000Z.tar.gz", "newer")
	testutil.WriteFile(t, h, "migrate/backups/20261016T010203.000000000Z/state/a.db", "older directory")
	testutil.WriteFile(t, h, "migrate/backups/README.txt", "note")
	testutil.WriteFile(t, h, "migrate/backups/20261018T010203.000000000Z", "a file without the extension")

	got, err := List(h)

	require.NoError(t, err)
	assert.Equal(t, []string{
		filepath.Join(h.MigrateDir(), "backups", "20261016T010203.000000000Z"),
		filepath.Join(h.MigrateDir(), "backups", "20261017T010203.000000000Z.tar.gz"),
	}, got)
}

func TestList_NoBackupsDirectoryIsEmpty(t *testing.T) {
	got, err := List(testutil.FixtureHome(t))

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestPrune_KeepsOnlyTheNewestBackup(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "migrate/backups/20261016T010203.000000000Z.tar.gz", "old")
	testutil.WriteFile(t, h, "migrate/backups/20261017T010203.000000000Z.tar.gz", "new")

	require.NoError(t, Prune(h, slog.New(slog.DiscardHandler)))

	got, err := List(h)
	require.NoError(t, err)
	assert.Equal(t, []string{filepath.Join(h.MigrateDir(), "backups", "20261017T010203.000000000Z.tar.gz")}, got)
}

func TestExists(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "present", "x")
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "an empty path", path: ""},
		{name: "a missing path", path: filepath.Join(h.Root(), "absent")},
		{name: "a present path", path: filepath.Join(h.Root(), "present"), want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Exists(tc.path)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.want, OnDisk(tc.path))
		})
	}
}
