package toggle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

type actionCase struct {
	name   string
	id     string
	key    string
	kind   problem.ErrorKind
	Locked bool
}

func (c actionCase) run(t *testing.T) {
	r := New(t)
	err := Invoke(t, r, c.id, invocation.Call{FolderID: FolderID, FolderKey: c.key})
	if c.kind != "" {
		if err == nil || problem.AsError(err).Kind != c.kind {
			t.Fatalf("err = %v, want kind %q", err, c.kind)
		}
		return
	}
	RequireNoError(t, err)
	got := len(r.Badges()) == 1
	if got != c.Locked {
		t.Fatalf("locked = %v, want %v", got, c.Locked)
	}
	entry, found, _ := r.Host().Storage.Get("locks/" + c.key)
	if !found || len(entry.Value) == 0 {
		t.Fatalf("no record stored for %q", c.key)
	}
}

func TestLockAndUnlockActions(t *testing.T) {
	tests := []actionCase{
		{name: "locks the worktree from its folder key", id: keeper.ActionLock, key: WorktreeKey, Locked: true},
		{name: "unlocks the worktree", id: keeper.ActionUnlock, key: WorktreeKey, Locked: false},
		{name: "refuses the repo home", id: keeper.ActionLock, key: RepoFolderKey, kind: problem.KindRefused},
		{name: "refuses a branch placeholder", id: keeper.ActionUnlock, key: BranchFolder, kind: problem.KindRefused},
		{name: "locks a detached branch that has a path", id: keeper.ActionLock, key: DetachedFolder, Locked: true},
		{name: "rejects a folder git does not own", id: keeper.ActionLock, key: "", kind: problem.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

const DetachedFolder = "repo:/work/app/branch:detached"
