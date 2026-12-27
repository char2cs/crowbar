package schedule_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

type protectCase struct {
	name  string
	locks gitspace.Locks
	want  bool
	fails bool
}

func (tc protectCase) run(t *testing.T) {
	deps := wire.NewDeps(wire.Ports{Locks: &tc.locks})
	locked, err := deps.Protector.Protect("s1", row.Folder{ID: "f1", Key: "wt:/a", Kind: row.KindWorktree})
	if locked != tc.want || errors.Is(err, planner.ErrFault) != tc.fails {
		t.Fatalf("locked = %v, %v", locked, err)
	}
	if want := []site.Folder{{ID: "f1", Owner: "wt:/a", Kind: scope.KindWorktree}}; !slices.Equal(tc.locks.Synced, want) {
		t.Fatalf("synced = %v", tc.locks.Synced)
	}
}

func TestProtectSyncsAndSaysWhetherTheRowIsLocked(t *testing.T) {
	locked := map[string]bool{"wt:/a": true}
	cases := []protectCase{
		{name: "locked by protection", locks: gitspace.Locks{Refused: locked}, want: true},
		{name: "locked though the decoration failed", locks: gitspace.Locks{Refused: locked, SyncErr: planner.ErrFault}, want: true, fails: true},
		{name: "unlock override kept"},
		{name: "sync fault", locks: gitspace.Locks{SyncErr: planner.ErrFault}, fails: true},
		{name: "check fault", locks: gitspace.Locks{Failure: planner.ErrFault}, fails: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
