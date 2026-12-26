package schedule_test

import (
	"cmp"
	"errors"
	"slices"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	schedulerow "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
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

type shown struct {
	row.Folders
	listed  []spec.Folder
	failure error
	written []string
}

func (s *shown) List(string) (
	[]spec.Folder,
	error,
) {
	return s.listed, s.failure
}

func (s *shown) Written(folder spec.Folder) {
	s.written = append(s.written, folder.ID)
}

type protectCase struct {
	name    string
	lock    protectingLock
	already bool
	listing error
	want    bool
	offered []string
}

func (tc protectCase) run(t *testing.T) {
	lock := tc.lock
	seen := &shown{listed: []spec.Folder{{ID: "f0"}, {ID: "f1"}}, failure: tc.listing}
	deps := wire.NewDeps(wire.Ports{Locks: &lock, Folders: seen, Rows: seen})
	folder := schedulerow.Folder{ID: "f1", Key: "wt:/a", Kind: schedulerow.KindWorktree, Locked: tc.already}
	locked, err := deps.Protector.Protect("s1", folder)
	if locked != tc.want || !errors.Is(err, cmp.Or(tc.lock.failure, tc.listing)) {
		t.Fatalf("locked = %v, %v", locked, err)
	}
	want := []site.Folder{{ID: "f1", Owner: "wt:/a", Kind: scope.KindWorktree}}
	if !slices.Equal(lock.synced, want) || !slices.Equal(seen.written, tc.offered) {
		t.Fatalf("synced = %v, offered = %v", lock.synced, seen.written)
	}
}

func TestProtectSyncsThenOffersTheRowItLocked(t *testing.T) {
	cases := []protectCase{
		{name: "locked by protection", lock: protectingLock{locked: true}, want: true, offered: []string{"f1"}},
		{name: "locked before is offered again", lock: protectingLock{locked: true}, already: true, want: true, offered: []string{"f1"}},
		{name: "locked though the decoration failed", lock: protectingLock{locked: true, failure: errProtect}, want: true, offered: []string{"f1"}},
		{name: "unlock override kept", lock: protectingLock{}},
		{name: "sync fault", lock: protectingLock{failure: errProtect}},
		{name: "listing fault", lock: protectingLock{locked: true}, listing: errProtect, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
