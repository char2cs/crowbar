package vcs_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type parseCase struct {
	name      string
	key       string
	wantFound bool
	want      lineage.Owner
}

func (tc parseCase) run(t *testing.T) {
	owner, found := vcs.NewKeys().Parse(tc.key)
	if found != tc.wantFound || owner != tc.want {
		t.Fatalf("Parse(%q) = %+v, %v", tc.key, owner, found)
	}
}

func TestParseClassifiesFolderKeys(t *testing.T) {
	cases := []parseCase{
		{name: "not a repo key", key: "plain"},
		{name: "repo", key: "repo:/r", wantFound: true, want: lineage.Owner{Kind: lineage.KindRepo, Root: "/r"}},
		{name: "worktree", key: vcs.NewKeys().Worktree("/r", "/r/wt"), wantFound: true, want: lineage.Owner{Kind: lineage.KindWorktree, Root: "/r", Path: "/r/wt"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
