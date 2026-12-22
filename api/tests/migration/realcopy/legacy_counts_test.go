package realcopy_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/realcopy"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestCountLegacy(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	got, err := realcopy.CountLegacy(t.Context(), home)
	require.NoError(t, err)
	require.Equal(t, counts.Threads+counts.Skipped, got.Threads)
	require.Positive(t, got.Workspaces)
	require.Equal(t, counts.ReviewThreads, got.ReviewThreads)
}

func TestCountLegacy_EmptyStore(t *testing.T) {
	t.Parallel()
	got, err := realcopy.CountLegacy(t.Context(), t.TempDir())
	require.NoError(t, err)
	require.Equal(t, realcopy.LegacyCounts{}, got)
}
