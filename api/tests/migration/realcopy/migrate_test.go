package realcopy_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
	"github.com/char2cs/crowbar/api/tests/migration/realcopy"
)

func TestRealCopy_MigrateKeepsEveryThreadAndNeverWritesTheSource(t *testing.T) {
	t.Parallel()
	source, counts := probe.Small(t)
	before, err := realcopy.Checksums(source)
	require.NoError(t, err)
	copied, err := realcopy.Open(t.Context(), source, t.TempDir())
	require.NoError(t, err)
	reported, err := copied.Migrate(t)
	require.NoError(t, err)
	require.Equal(t, int64(counts.Threads), reported.Threads)
	require.Equal(t, counts.Skipped, len(skippedThreads(t, copied)))
	after, err := realcopy.Checksums(source)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.FileExists(t, copied.Home.LayoutFile())
}
