package realcopy_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
	"github.com/char2cs/crowbar/api/tests/migration/realcopy"
	"github.com/char2cs/crowbar/api/tests/migration/realcopy/internal/guard"
	"github.com/char2cs/crowbar/api/tests/migration/world"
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
	requireEveryThreadAccounted(t, copied, reported)
	after, err := realcopy.Checksums(source)
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func requireEveryThreadAccounted(
	t *testing.T,
	copied realcopy.Store,
	reported world.ReportCounts,
) {
	t.Helper()
	skipped := skippedThreads(t, copied)
	for _, line := range skipped {
		t.Log(line)
		require.NotContains(t, line, "unplaced_chats", "develop reads these chats, so the upgrade has to keep them")
	}
	require.Equal(t, int64(copied.Before.Threads), reported.Threads+int64(len(skipped)))
}

func skippedThreads(
	t *testing.T,
	copied realcopy.Store,
) (
	lines []string,
) {
	t.Helper()
	ledger, err := os.ReadFile(filepath.Join(copied.Home.MigrateDir(), "ledger.jsonl"))
	require.NoError(t, err)
	for line := range strings.SplitSeq(string(ledger), "\n") {
		if strings.Contains(line, `"kind":"checkpoint"`) && strings.Contains(line, `"skipped-thread:`) {
			lines = append(lines, line)
		}
	}
	return lines
}
