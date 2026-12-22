package corpus_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestReposCarryTheirShapes(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	view := probe.StateFile(home, "view.db")
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"every repo", "SELECT COUNT(*) FROM repositories", counts.Repos},
		{"deleting repos", "SELECT COUNT(*) FROM repositories WHERE deleting = 1", counts.DeletingRepos},
		{"repos with an icon", "SELECT COUNT(*) FROM repositories WHERE avatar_has_icon = 1", counts.IconedRepos},
		{"repos with a label", "SELECT COUNT(*) FROM repositories WHERE avatar_label <> ''", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, probe.Count(t, view, tc.query))
		})
	}
}

func TestRepoIconsSitBesideTheirRepo(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	icons, err := filepath.Glob(filepath.Join(home, "projects", "*", "*", "icon"))
	require.NoError(t, err)
	require.Len(t, icons, counts.IconedRepos)
}

func TestOutsidePathRepoLivesOutsideItsProject(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	view := probe.StateFile(home, "view.db")
	repos := probe.Texts(t, view, "SELECT repositories.path FROM repositories JOIN projects ON projects.id = repositories.project_id")
	projects := probe.Texts(t, view, "SELECT path FROM projects")
	var outside int
	for _, repo := range repos {
		if !underAny(repo, projects) {
			outside++
		}
	}
	require.Equal(t, counts.OutsidePathRepos, outside)
	for _, repo := range repos {
		info, err := os.Stat(repo)
		require.NoError(t, err)
		require.True(t, info.IsDir())
	}
}

func underAny(
	path string,
	roots []string,
) bool {
	for _, root := range roots {
		if strings.HasPrefix(path, root+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
