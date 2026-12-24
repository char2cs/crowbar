package setup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/tests/provisiongit"
)

type stubKeys struct{}

func (stubKeys) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	return provisiongit.NewKeys().Parse(key)
}

func (stubKeys) Placed(
	key string,
	path *string,
) (
	owner lineage.Owner,
	found bool,
) {
	return provisiongit.NewKeys().Placed(key, path)
}

func (stubKeys) Worktree(
	root string,
	path string,
) string {
	return provisiongit.NewKeys().Worktree(root, path)
}

type ownerOfCase struct {
	name      string
	key       string
	wantFound bool
	want      lineage.Owner
}

func (tc ownerOfCase) run(t *testing.T) {
	owner, found := setup.OwnerOf(stubKeys{}, tc.key)
	if found != tc.wantFound || owner != tc.want {
		t.Fatalf("owner = %+v found = %v", owner, found)
	}
}

func TestOwnerOf(t *testing.T) {
	cases := []ownerOfCase{
		{name: "empty key", key: ""},
		{name: "foreign key", key: "user:folder"},
		{name: "repo", key: "repo:/r", wantFound: true, want: lineage.Owner{Kind: lineage.KindRepo, Root: "/r"}},
		{name: "worktree", key: "repo:/r/wt:/w", wantFound: true, want: lineage.Owner{Kind: lineage.KindWorktree, Root: "/r", Path: "/w"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type dirOfCase struct {
	name  string
	owner lineage.Owner
	want  string
}

func (tc dirOfCase) run(t *testing.T) {
	if got := setup.DirOf(tc.owner); got != tc.want {
		t.Fatalf("dir = %q, want %q", got, tc.want)
	}
}

func TestDirOf(t *testing.T) {
	cases := []dirOfCase{
		{name: "repo uses its root", owner: lineage.Owner{Kind: lineage.KindRepo, Root: "/r", Path: "/ignored"}, want: "/r"},
		{name: "worktree uses its path", owner: lineage.Owner{Kind: lineage.KindWorktree, Root: "/r", Path: "/w"}, want: "/w"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
