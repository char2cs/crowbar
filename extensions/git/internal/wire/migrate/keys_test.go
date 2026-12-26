package migrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/migrate"
)

type rootCase struct {
	name      string
	key       string
	wantRoot  string
	wantFound bool
}

func (tc rootCase) run(keys record.Keys) func(t *testing.T) {
	return func(t *testing.T) {
		root, found := keys.Root(tc.key)
		if root != tc.wantRoot {
			t.Fatalf("Root(%q) = %q, want %q", tc.key, root, tc.wantRoot)
		}
		if found != tc.wantFound {
			t.Fatalf("Root(%q) found = %v, want %v", tc.key, found, tc.wantFound)
		}
	}
}

func TestKeysRootReadsTheOwnerKey(t *testing.T) {
	keys := wire.NewDeps(wire.Ports{}).Keys
	cases := []rootCase{
		{"repo", "repo:/work/app", "/work/app", true},
		{"worktree", "repo:/work/app/wt:/work/wt", "/work/app", true},
		{"placeholder", "repo:/work/app/branch:feat", "/work/app", true},
		{"other", "folder-1", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(keys))
	}
}

func TestKeysWorktreeBuildsTheOwnerKey(t *testing.T) {
	keys := wire.NewDeps(wire.Ports{}).Keys
	if got := keys.Worktree("/work/app", "/work/wt/old"); got != "repo:/work/app/wt:/work/wt/old" {
		t.Fatalf("Worktree = %q", got)
	}
}
