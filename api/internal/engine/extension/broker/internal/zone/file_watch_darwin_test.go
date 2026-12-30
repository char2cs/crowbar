package zone

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writtenInPlace(
	t *testing.T,
	file string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(file, []byte("new"), 0o600))
}

func removed(
	t *testing.T,
	file string,
) {
	t.Helper()
	require.NoError(t, os.Remove(file))
}

func renamedAway(
	t *testing.T,
	file string,
) {
	t.Helper()
	require.NoError(t, os.Rename(file, filepath.Join(t.TempDir(), "away")))
}

func linked(
	t *testing.T,
	file string,
) {
	t.Helper()
	require.NoError(t, os.Symlink(file, file+".link"))
}

func watchedFile(t *testing.T) (
	watched watch,
	file string,
) {
	t.Helper()
	file = filepath.Join(t.TempDir(), "localtime")
	require.NoError(t, os.WriteFile(file, []byte("old"), 0o600))
	watched, err := watchFile(file)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, watched.Close()) })
	return watched, file
}

func TestFileWatch_WaitReturnsForAChange(t *testing.T) {
	tests := []struct {
		name   string
		change func(*testing.T, string)
	}{
		{"a file written in place", writtenInPlace},
		{"a file removed", removed},
		{"a file renamed away", renamedAway},
		{"a link made", linked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			watched, file := watchedFile(t)

			tt.change(t, file)

			require.NoError(t, watched.Wait())
		})
	}
}

func TestFileWatch_FollowsAFileMadeAfterwards(t *testing.T) {
	file := filepath.Join(t.TempDir(), "localtime")
	watched, err := watchFile(file)
	require.NoError(t, err)
	defer func() { assert.NoError(t, watched.Close()) }()
	made, err := os.Create(file)
	require.NoError(t, err)
	require.NoError(t, watched.Wait())

	_, err = made.WriteString("zone")
	require.NoError(t, err)
	require.NoError(t, made.Close())

	require.NoError(t, watched.Wait())
}

func TestFileWatch_CloseEndsTheWait(t *testing.T) {
	watched, err := watchFile(filepath.Join(t.TempDir(), "localtime"))
	require.NoError(t, err)
	waited := make(chan error, 1)
	go func() { waited <- watched.Wait() }()

	require.NoError(t, watched.Close())

	require.ErrorIs(t, <-waited, os.ErrClosed)
}

func TestFileWatch_WaitAfterCloseSaysItIsClosed(t *testing.T) {
	watched, err := watchFile(filepath.Join(t.TempDir(), "localtime"))
	require.NoError(t, err)
	require.NoError(t, watched.Close())

	require.ErrorIs(t, watched.Wait(), os.ErrClosed)
}
