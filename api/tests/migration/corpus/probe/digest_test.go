package probe_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestDigestKeysEveryFileByItsRelativePath(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(home, "state"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(home, "LAYOUT"), []byte("1\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(home, "state", "view.db"), []byte("rows"), 0o600))
	before := probe.Digest(t, home)

	require.NoError(t, os.WriteFile(filepath.Join(home, "state", "view.db"), []byte("changed"), 0o600))
	after := probe.Digest(t, home)

	require.Len(t, before, 2)
	require.Equal(t, before["LAYOUT"], after["LAYOUT"])
	require.NotEqual(t, before[filepath.Join("state", "view.db")], after[filepath.Join("state", "view.db")])
}
