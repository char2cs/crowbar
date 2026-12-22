package realcopy_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
	"github.com/char2cs/crowbar/api/tests/migration/realcopy"
)

func TestRealCopy_MigrateKeepsEveryThreadAndNeverWritesTheSource(t *testing.T) {
	t.Parallel()
	source, _ := probe.Small(t)
	before, err := realcopy.Checksums(source)
	require.NoError(t, err)
	copied, err := realcopy.Open(t.Context(), source, t.TempDir())
	require.NoError(t, err)
	reported, err := copied.Migrate(t)
	require.NoError(t, err)
	require.GreaterOrEqual(t, reported.Threads+reported.Skipped, int64(copied.Before.Threads))
	after, err := realcopy.Checksums(source)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.FileExists(t, copied.Home.LayoutFile())
}
