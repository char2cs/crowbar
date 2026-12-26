package threaddata_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threaddata"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadDataImpl_NeverOverwritesAFileInTheThreadDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)
	testutil.WriteFile(t, h, "threads/c1/relay/r1.json", "newer")

	require.NoError(t, runThreadData(t, h, threaddata.Impl(onDisk)))

	got, err := os.ReadFile(filepath.Join(h.Root(), "threads/c1/relay/r1.json"))
	require.NoError(t, err)
	assert.Equal(t, "newer", string(got))
	assert.Equal(t, int64(4), lastCounts(t, h)["moved_files"])
}
