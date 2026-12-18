package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

func TestKeysParseAndBuildOwnerKeys(t *testing.T) {
	keys := rig.New(t).Deps().Keys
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
			rig.RequireEqual(t, got, tc.want)
			rig.RequireEqual(t, found, tc.found)
		})
	}
	rig.RequireEqual(t, keys.Worktree("/r", "/w"), folder.WorktreeKey("/r", "/w"))
}
