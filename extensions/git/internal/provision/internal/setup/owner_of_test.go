package setup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
)

type stubKeys struct{}

func (stubKeys) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	return rig.TestKeys{}.Parse(key)
}

func (stubKeys) Worktree(
	root string,
	path string,
) string {
	return rig.TestKeys{}.Worktree(root, path)
}

func TestSessionOwner(t *testing.T) {
	session := setup.NewSession(setup.Deps{Keys: stubKeys{}})
	cases := []struct {
		name      string
		key       string
		wantFound bool
		want      lineage.Owner
	}{
		{name: "empty key", key: ""},
		{name: "foreign key", key: "user:folder"},
		{name: "repo", key: "repo:/r", wantFound: true, want: lineage.Owner{Kind: lineage.KindRepo, Root: "/r"}},
		{name: "worktree", key: "repo:/r/wt:/w", wantFound: true, want: lineage.Owner{Kind: lineage.KindWorktree, Root: "/r", Path: "/w"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			owner, found := session.Owner(tc.key)
			if found != tc.wantFound || owner != tc.want {
				t.Fatalf("owner = %+v found = %v", owner, found)
			}
		})
	}
}

func TestDirOf(t *testing.T) {
	cases := []struct {
		name  string
		owner lineage.Owner
		want  string
	}{
		{name: "repo uses its root", owner: lineage.Owner{Kind: lineage.KindRepo, Root: "/r", Path: "/ignored"}, want: "/r"},
		{name: "worktree uses its path", owner: lineage.Owner{Kind: lineage.KindWorktree, Root: "/r", Path: "/w"}, want: "/w"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := setup.DirOf(tc.owner); got != tc.want {
				t.Fatalf("dir = %q, want %q", got, tc.want)
			}
		})
	}
}
