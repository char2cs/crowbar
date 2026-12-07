package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpacesCarryTheirShapes(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	view := stateFile(home, "view.db")
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"every project", "SELECT COUNT(*) FROM projects", counts.Spaces - counts.OutsidePathRepos},
		{"deleting projects", "SELECT COUNT(*) FROM projects WHERE deleting = 1", counts.DeletingSpaces},
		{"project with an icon", "SELECT COUNT(*) FROM projects WHERE avatar_has_icon = 1", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, count(t, view, tc.query))
		})
	}
}

func TestSpaceFoldersAreCarriedByTheTrees(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	var folders int
	for _, event := range storedEvents(t, stateFile(home, "events", "tree.db")) {
		folders += len(patchedField(t, event, "/folders"))
	}
	require.Equal(t, counts.UserFolders, folders)
}
