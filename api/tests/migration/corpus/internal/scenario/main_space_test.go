package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestMainSpaceHoldsRepoShapes(t *testing.T) {
	t.Parallel()
	_, counts := probe.Small(t)
	cases := []struct {
		name string
		got  int
		want int
	}{
		{"repo outside its project", counts.OutsidePathRepos, 1},
		{"repos with an icon", counts.IconedRepos, 2},
		{"deleting repo", counts.DeletingRepos, 1},
		{"user folders", counts.UserFolders, 3},
		{"repos", counts.Repos, 7},
		{"default checkouts", counts.DefaultCheckouts, counts.Repos},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.got)
		})
	}
}
