package branchout_test

import (
	"testing"

	branchoutowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

func TestKeysParseAndBuildOwnerKeys(t *testing.T) {
	keys := newRig(t).deps().Keys
	cases := []struct {
		name  string
		key   string
		want  branchoutowner.Owner
		found bool
	}{
		{"repo", owner.RepoKey("/r"), branchoutowner.Owner{Kind: branchoutowner.KindRepo, Root: "/r"}, true},
		{"worktree", owner.WorktreeKey("/r", "/w"), branchoutowner.Owner{Kind: branchoutowner.KindWorktree, Root: "/r", Path: "/w"}, true},
		{"placeholder", owner.BranchKey("/r", "main"), branchoutowner.Owner{Kind: branchoutowner.KindPlaceholder, Root: "/r"}, true},
		{"user folder", "user:1", branchoutowner.Owner{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, found := keys.Parse(tc.key)
			requireEqual(t, got, tc.want)
			requireEqual(t, found, tc.found)
		})
	}
	requireEqual(t, keys.Worktree("/r", "/w"), owner.WorktreeKey("/r", "/w"))
}
