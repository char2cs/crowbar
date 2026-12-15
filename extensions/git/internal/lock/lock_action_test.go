package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type actionCase struct {
	name   string
	id     string
	key    string
	kind   guest.ErrorKind
	locked bool
}

func (c actionCase) run(t *testing.T) {
	r := newRig(t)
	err := invoke(t, r, c.id, guest.Call{FolderID: folderID, FolderKey: c.key})
	if c.kind != "" {
		if err == nil || guest.AsError(err).Kind != c.kind {
			t.Fatalf("err = %v, want kind %q", err, c.kind)
		}
		return
	}
	requireNoError(t, err)
	got := len(r.badges()) == 1
	if got != c.locked {
		t.Fatalf("locked = %v, want %v", got, c.locked)
	}
	entry, found, _ := r.host.Storage.Get("locks/" + c.key)
	if !found || len(entry.Value) == 0 {
		t.Fatalf("no record stored for %q", c.key)
	}
}

func TestLockAndUnlockActions(t *testing.T) {
	tests := []actionCase{
		{name: "locks the worktree from its folder key", id: lock.ActionLock, key: worktreeKey, locked: true},
		{name: "unlocks the worktree", id: lock.ActionUnlock, key: worktreeKey, locked: false},
		{name: "refuses the repo home", id: lock.ActionLock, key: repoFolderKey, kind: guest.KindRefused},
		{name: "refuses a branch placeholder", id: lock.ActionUnlock, key: branchFolder, kind: guest.KindRefused},
		{name: "rejects a folder git does not own", id: lock.ActionLock, key: "", kind: guest.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
