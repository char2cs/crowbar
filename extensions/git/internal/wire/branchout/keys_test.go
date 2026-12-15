package branchout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestKeysParseAndBuildOwnerKeys(t *testing.T) {
	keys := newRig(t).deps().Keys
	cases := []struct {
		name  string
		key   string
		want  branchout.Owner
		found bool
	}{
		{"repo", folder.RepoKey("/r"), branchout.Owner{Kind: branchout.KindRepo, Root: "/r"}, true},
		{"worktree", folder.WorktreeKey("/r", "/w"), branchout.Owner{Kind: branchout.KindWorktree, Root: "/r", Path: "/w"}, true},
		{"placeholder", folder.BranchKey("/r", "main"), branchout.Owner{Kind: branchout.KindPlaceholder, Root: "/r"}, true},
		{"user folder", "user:1", branchout.Owner{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, found := keys.Parse(tc.key)
			requireEqual(t, got, tc.want)
			requireEqual(t, found, tc.found)
		})
	}
	requireEqual(t, keys.Worktree("/r", "/w"), folder.WorktreeKey("/r", "/w"))
}
