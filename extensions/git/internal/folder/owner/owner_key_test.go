package owner_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type keysRoundTripThroughParseKeyCase struct {
	name string
	key  string
	want owner.Owner
}

func (tc keysRoundTripThroughParseKeyCase) run(t *testing.T) {
	got, found := owner.ParseKey(tc.key)
	if !found || got != tc.want {
		t.Fatalf("ParseKey(%q) = %+v, %v; want %+v", tc.key, got, found, tc.want)
	}
}

func TestKeysRoundTripThroughParseKey(t *testing.T) {
	tests := []keysRoundTripThroughParseKeyCase{
		{name: "repo", key: owner.RepoKey("/r"), want: owner.Owner{Kind: owner.KindRepo, Root: "/r"}},
		{name: "worktree", key: owner.WorktreeKey("/r", "/r/wt"), want: owner.Owner{Kind: owner.KindWorktree, Root: "/r", Path: "/r/wt"}},
		{name: "placeholder", key: owner.BranchKey("/r", "feat"), want: owner.Owner{Kind: owner.KindPlaceholder, Root: "/r", Branch: "feat"}},
		{name: "placeholder first when earlier", key: "repo:/r/branch:a/wt:b", want: owner.Owner{Kind: owner.KindPlaceholder, Root: "/r", Branch: "a/wt:b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestParseKeyRejectsForeignKeys(t *testing.T) {
	for _, key := range []string{"", "other:/r", "/r"} {
		if _, found := owner.ParseKey(key); found {
			t.Fatalf("ParseKey(%q) found an owner", key)
		}
	}
}
