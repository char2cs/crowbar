package threaddata_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threaddata"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadDataImpl_IgnoresStrayFilesAndUnrelatedDirectories(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)
	testutil.WriteFile(t, h, "chats/.DS_Store", "finder")
	testutil.WriteFile(t, h, "chats/c3/notes.txt", "not thread data")
	testutil.WriteFile(t, h, "projects/p1/r1/workspaces/c4/worktree/file", "checkout")

	require.NoError(t, runThreadData(t, h, threaddata.Impl(onDisk)))

	assert.Equal(t, migratetally.Counts{"moved_files": 5, "rewritten_refs": 0}, lastCounts(t, h))
	assert.FileExists(t, filepath.Join(h.Root(), "chats/.DS_Store"))
	assert.NoDirExists(t, filepath.Join(h.Root(), "threads/c3"))
	assert.NoDirExists(t, filepath.Join(h.Root(), "threads/c4"))
}
