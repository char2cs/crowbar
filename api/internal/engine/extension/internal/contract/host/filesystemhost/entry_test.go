package filesystemhost_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
)

func TestFsEntriesDescribeFilesAndDirectories(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	files := h.Files(gatetest.GrantBook{capabilityRead: nil})
	file := filepath.Join(h.Space, "a.txt")
	modified := time.UnixMilli(1_700_000_000_000)
	require.NoError(t, os.WriteFile(file, []byte("hello world"), 0o600))
	require.NoError(t, os.Chtimes(file, modified, modified))
	require.NoError(t, os.Mkdir(filepath.Join(h.Space, "sub"), 0o755))

	listed, err := files.List(h.Ctx(), h.Space)
	require.NoError(t, err)
	statted, err := files.Stat(h.Ctx(), file)
	require.NoError(t, err)

	require.Len(t, listed.Ok, 2)
	require.Equal(t, "a.txt", listed.Ok[0].Name)
	require.False(t, listed.Ok[0].Dir)
	require.EqualValues(t, len("hello world"), listed.Ok[0].Size)
	require.EqualValues(t, modified.UnixMilli(), listed.Ok[0].ModifiedMs)
	require.Equal(t, "sub", listed.Ok[1].Name)
	require.True(t, listed.Ok[1].Dir)
	require.Equal(t, listed.Ok[0], statted.Ok)
}
