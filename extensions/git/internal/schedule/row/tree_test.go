package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

func worktree(
	key string,
	parent string,
) row.Folder {
	return row.Folder{Key: key, Parent: parent, Kind: row.KindWorktree}
}

func TestRootOfClimbsWorktreesOnly(t *testing.T) {
	all := []row.Folder{
		{Key: "repo", Kind: row.KindRepo},
		worktree("dev", "repo"),
		worktree("feat", "dev"),
		worktree("fix", "feat"),
		worktree("ring-a", "ring-b"),
		worktree("ring-b", "ring-a"),
	}
	cases := map[string]string{"fix": "dev", "feat": "dev", "dev": "dev", "repo": "repo", "ring-a": "ring-a"}
	for key, want := range cases {
		target, _ := row.ByKey(all, key)
		if got := row.RootOf(all, target); got.Key != want {
			t.Fatalf("root of %s = %s, want %s", key, got.Key, want)
		}
	}
}

func TestParentOfARootIsNone(t *testing.T) {
	all := []row.Folder{{Key: "repo", Kind: row.KindRepo}, worktree("dev", "repo"), worktree("feat", "dev")}
	if _, found := row.ParentOf(all, all[1]); found {
		t.Fatal("the repository counted as a parent branch")
	}
	if parent, found := row.ParentOf(all, all[2]); !found || parent.Key != "dev" {
		t.Fatalf("parent = %+v, %v", parent, found)
	}
}
