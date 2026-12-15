package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

type parseCase struct {
	name  string
	key   string
	want  provision.Owner
	found bool
}

func (tc parseCase) run(t *testing.T) {
	keys := wire.NewDeps(wire.Ports{}).Keys
	got, found := keys.Parse(tc.key)
	if found != tc.found || got != tc.want {
		t.Fatalf("parse = %+v %v, want %+v %v", got, found, tc.want, tc.found)
	}
}

func TestKeysParse(t *testing.T) {
	cases := []parseCase{
		{name: "repo", key: "repo:/work/app", want: provision.Owner{Kind: provision.KindRepo, Root: "/work/app"}, found: true},
		{name: "worktree", key: "repo:/work/app/wt:/work/wt", want: provision.Owner{Kind: provision.KindWorktree, Root: "/work/app", Path: "/work/wt"}, found: true},
		{name: "placeholder", key: "repo:/work/app/branch:dev", want: provision.Owner{Kind: provision.KindPlaceholder, Root: "/work/app", Branch: "dev"}, found: true},
		{name: "foreign", key: "user:folder"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestKeysWorktreeBuildsTheOwnerKey(t *testing.T) {
	keys := wire.NewDeps(wire.Ports{}).Keys
	if got := keys.Worktree("/work/app", "/work/wt"); got != "repo:/work/app/wt:/work/wt" {
		t.Fatalf("key = %q", got)
	}
}
