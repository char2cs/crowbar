package row_test

import (
	"testing"

	domainowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	domainownerx "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
)

func TestKeysParseAndBuildOwnerKeys(t *testing.T) {
	keys := row.OwnerKeys()
	cases := []struct {
		name  string
		key   string
		want  domainowner.Owner
		found bool
	}{
		{"repo", domainownerx.RepoKey("/r"), domainowner.Owner{Kind: domainowner.KindRepo, Root: "/r"}, true},
		{"worktree", domainownerx.WorktreeKey("/r", "/w"), domainowner.Owner{Kind: domainowner.KindWorktree, Root: "/r", Path: "/w"}, true},
		{"placeholder", domainownerx.BranchKey("/r", "main"), domainowner.Owner{Kind: domainowner.KindPlaceholder, Root: "/r"}, true},
		{"user folder", "user:1", domainowner.Owner{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, found := keys.Parse(tc.key)
			requireEqual(t, [2]any{got, found}, [2]any{tc.want, tc.found})
		})
	}
	requireEqual(t, keys.Worktree("/r", "/w"), domainownerx.WorktreeKey("/r", "/w"))
}

func TestKeysPlacedCountsABranchRowWithAPathAsAWorktree(t *testing.T) {
	path := "/w"
	got, _ := row.OwnerKeys().Placed(domainownerx.BranchKey("/r", "main"), &path)
	requireEqual(t, got, domainowner.Owner{Kind: domainowner.KindWorktree, Root: "/r", Path: path})
	got, _ = row.OwnerKeys().Placed(domainownerx.BranchKey("/r", "main"), nil)
	requireEqual(t, got.Kind, domainowner.KindPlaceholder)
}
