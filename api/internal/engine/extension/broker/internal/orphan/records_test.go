package orphan_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
)

func TestStore_AddThenRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "records")
	store, err := orphan.NewStore(dir)
	require.NoError(t, err)
	pid := os.Getpid()
	path := filepath.Join(dir, strconv.Itoa(pid)+".json")

	require.NoError(t, store.Add(pid))
	require.FileExists(t, path)

	require.NoError(t, store.Remove(pid))
	require.NoFileExists(t, path)
	require.NoError(t, store.Remove(pid), "removing an absent record is not an error")
}

func TestStore_AddIgnoresAnEndedProcess(t *testing.T) {
	dir := t.TempDir()
	store, err := orphan.NewStore(dir)
	require.NoError(t, err)

	require.NoError(t, store.Add(1<<22))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, entries)
}
