package realcopy_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/realcopy"
	"github.com/char2cs/crowbar/api/tests/migration/realcopy/internal/guard"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestOpenRealCopy_RefusesTheLiveHome(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	live := filepath.Join(userHome, ".crowbar")
	require.NoError(t, os.MkdirAll(live, 0o700))
	scratch := t.TempDir()
	_, err := realcopy.Open(t.Context(), live, scratch)
	require.ErrorIs(t, err, guard.ErrProtected)
	require.NoDirExists(t, filepath.Join(scratch, "home"))
}

func TestOpenRealCopy_CountsTheLegacyStore(t *testing.T) {
	t.Parallel()
	source, counts := probe.Small(t)
	copied, err := realcopy.Open(t.Context(), source, t.TempDir())
	require.NoError(t, err)
	require.Equal(t, counts.Threads+counts.Skipped, copied.Before.Threads)
	require.Equal(t, counts.ReviewThreads, copied.Before.ReviewThreads)
}

func TestRealCopy_MaintainerStore(t *testing.T) {
	source, provided := realcopy.Source()
	if !provided {
		t.Skipf("no real store copy: set %s to a directory copied from a Crowbar home", realcopy.Env)
	}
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
}
