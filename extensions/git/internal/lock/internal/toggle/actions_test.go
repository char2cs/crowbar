package toggle_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestActionsExposeTheirIds(t *testing.T) {
	routes := lockhost.New(t).Service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	want := []string{keeper.ActionLock, keeper.ActionUnlock}
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}

type actionCase struct {
	name   string
	id     string
	key    string
	kind   problem.ErrorKind
	Locked bool
}

func (c actionCase) run(t *testing.T) {
	r := lockhost.New(t)
	err := lockhost.Invoke(t, r, c.id, invocation.Call{FolderID: lockhost.FolderID, FolderKey: c.key})
	if c.kind != "" {
		if err == nil || problem.AsError(err).Kind != c.kind {
			t.Fatalf("err = %v, want kind %q", err, c.kind)
		}
		return
	}
	assertion.RequireNoError(t, err)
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
		{name: "locks the worktree from its folder key", id: keeper.ActionLock, key: lockhost.WorktreeKey, Locked: true},
		{name: "unlocks the worktree", id: keeper.ActionUnlock, key: lockhost.WorktreeKey, Locked: false},
		{name: "refuses the repo home", id: keeper.ActionLock, key: lockhost.RepoFolderKey, kind: problem.KindRefused},
		{name: "refuses a branch placeholder", id: keeper.ActionUnlock, key: lockhost.BranchFolder, kind: problem.KindRefused},
		{name: "rejects a folder git does not own", id: keeper.ActionLock, key: "", kind: problem.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestUnlockActionClearsTheLock(t *testing.T) {
	r := lockhost.New(t)
	call := invocation.Call{FolderID: lockhost.FolderID, FolderKey: lockhost.WorktreeKey}
	assertion.RequireNoError(t, lockhost.Invoke(t, r, keeper.ActionLock, call))
	assertion.RequireNoError(t, lockhost.Invoke(t, r, keeper.ActionUnlock, call))
	if len(r.Badges()) != 0 {
		t.Fatalf("badges = %v", r.Badges())
	}
}
