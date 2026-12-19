package archive

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestVerify_RefusesAnArchiveThatDoesNotReadBackAsWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.tar.gz")
	a, err := Write(path, func(a *Archiver) error { return a.AddBytes("LAYOUT", []byte("1\n")) })
	require.NoError(t, err)
	require.NoError(t, Verify(path, a.Sums()))

	other := Digests{"LAYOUT": a.Sums()["LAYOUT"], "state/view.db": a.Sums()["LAYOUT"]}

	require.ErrorContains(t, Verify(path, other), "does not read back as written")
}

func TestWrite_CountsTheBytesOfTheTreesItAdds(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "abc")
	testutil.WriteFile(t, h, "state/sub/b.db", "de")
	path := filepath.Join(t.TempDir(), "b.tar.gz")

	a, err := Write(path, func(a *Archiver) error {
		return a.AddTree(h.State(), "state", func(string, string, fs.DirEntry) bool { return false })
	})

	require.NoError(t, err)
	assert.Equal(t, int64(5), a.Bytes())
	assert.Contains(t, a.Sums(), "state/a.db")
	assert.Contains(t, a.Sums(), "state/sub/b.db")
}
