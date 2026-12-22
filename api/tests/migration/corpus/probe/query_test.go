package probe_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestStateFileNamesAPathUnderTheStateDirectory(t *testing.T) {
	t.Parallel()

	require.Equal(t, filepath.Join("home", "state", "store", "a.db"), probe.StateFile("home", "store", "a.db"))
}

func TestTextsAndCountReadTheSameRows(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	view := probe.StateFile(home, "view.db")

	names := probe.Texts(t, view, "SELECT name FROM projects")

	require.NotEmpty(t, names)
	require.Len(t, names, probe.Count(t, view, "SELECT COUNT(*) FROM projects"))
	require.Equal(t, 1, probe.Count(t, view, "SELECT COUNT(*) FROM projects WHERE name = ?", "scratch"))
	require.Len(t, names, counts.Spaces-counts.OutsidePathRepos)
}
