package migration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTerminalSessionsKeepTheirBuffers(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	view := stateFile(home, "view.db")
	require.Equal(t, counts.TerminalThreads, count(t, view, "SELECT COUNT(*) FROM terminal_sessions"))
	require.Equal(t, 2, count(t, view, "SELECT COUNT(*) FROM terminal_profiles"))

	var buffers []string
	for _, pattern := range []string{"*/*/workspaces/*/storages/*.buf", "*/workspaces/*/storages/*.buf"} {
		matches, err := filepath.Glob(filepath.Join(home, "projects", pattern))
		require.NoError(t, err)
		buffers = append(buffers, matches...)
	}
	require.Len(t, buffers, counts.TerminalBuffers)

	for _, session := range texts(t, view, "SELECT chat_id || '/storages/' || session_id || '.buf' FROM terminal_sessions") {
		require.Len(t, filterSuffix(buffers, session), 1)
	}
	for _, buffer := range buffers {
		data, err := os.ReadFile(buffer)
		require.NoError(t, err)
		require.NotEmpty(t, data)
	}
}

func filterSuffix(
	paths []string,
	suffix string,
) (matched []string) {
	for _, path := range paths {
		if filepath.Base(filepath.Dir(filepath.Dir(path)))+"/storages/"+filepath.Base(path) == suffix {
			matched = append(matched, path)
		}
	}
	return matched
}
