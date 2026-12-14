package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration"
)

func TestCountLegacy(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	got, err := migration.CountLegacy(t.Context(), home)
	require.NoError(t, err)
	require.Equal(t, counts.Threads+counts.Skipped, got.Threads)
	require.Positive(t, got.Workspaces)
	require.Equal(t, counts.ReviewThreads, got.ReviewThreads)
}

func TestCountLegacy_EmptyStore(t *testing.T) {
	t.Parallel()
	got, err := migration.CountLegacy(t.Context(), t.TempDir())
	require.NoError(t, err)
	require.Equal(t, migration.RealcopyLegacyCounts{}, got)
}
