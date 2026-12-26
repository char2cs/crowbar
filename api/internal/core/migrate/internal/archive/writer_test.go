package archive

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func keepAll(
	string,
	string,
	fs.DirEntry,
) bool {
	return false
}

func TestWriter_CountsTheBytesOfTheTreesItAdds(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "abc")
	testutil.WriteFile(t, h, "state/sub/b.db", "de")
	path := filepath.Join(t.TempDir(), "b.tar.gz")

	a, err := Write(path, func(a *Writer) error {
		return a.AddTree(h.State(), "state", keepAll)
	})

	require.NoError(t, err)
	assert.Equal(t, int64(5), a.Bytes())
	assert.Contains(t, a.Sums(), "state/a.db")
	assert.Contains(t, a.Sums(), "state/sub/b.db")
}
