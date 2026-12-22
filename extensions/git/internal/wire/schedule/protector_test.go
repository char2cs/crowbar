package schedule_test

import (
	"errors"
	"slices"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
)

var errProtect = errors.New("protect")

type protectingLock struct {
	locked  bool
	failure error
	synced  []site.Folder
}

func (l *protectingLock) Check(
	string,
	scope.Operation,
) error {
	if l.locked {
		return veto.RefusedError{Operation: scope.Rename}
	}
	return nil
}

func (l *protectingLock) SyncProtected(folder site.Folder) error {
	l.synced = append(l.synced, folder)
	return l.failure
}

type protectCase struct {
	name string
	lock protectingLock
	want bool
}

func (tc protectCase) run(t *testing.T) {
	lock := tc.lock
	locked, err := wire.NewDeps(wire.Ports{Locks: &lock}).Protector.Protect(row.Folder{ID: "f1", Key: "wt:/a", Kind: row.KindWorktree})
	if locked != tc.want || !errors.Is(err, tc.lock.failure) {
		t.Fatalf("locked = %v, %v", locked, err)
	}
	want := []site.Folder{{ID: "f1", Owner: "wt:/a", Kind: scope.KindWorktree}}
	if !slices.Equal(lock.synced, want) {
		t.Fatalf("synced = %v, want %v", lock.synced, want)
	}
}

func TestProtectSyncsThenReportsTheLock(t *testing.T) {
	cases := []protectCase{
		{name: "locked by protection", lock: protectingLock{locked: true}, want: true},
		{name: "unlock override kept", lock: protectingLock{}},
		{name: "sync fault", lock: protectingLock{failure: errProtect}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
