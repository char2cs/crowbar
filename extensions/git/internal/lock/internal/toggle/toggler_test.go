package toggle_test

import (
	"errors"
	"testing"

	folderrecord "github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

var errListing = errors.New("listing")

type switched struct {
	locked []site.Folder
}

func (s *switched) Lock(folder site.Folder) error {
	s.locked = append(s.locked, folder)
	return nil
}

func (s *switched) Unlock(site.Folder) error {
	return nil
}

type rows struct {
	path    *string
	failure error
}

func (r rows) List(string) (
	[]store.Entry,
	error,
) {
	return []store.Entry{{Spec: folderrecord.Spec{Key: "repo:/r/branch:b", Path: r.path}}}, r.failure
}

type targetCase struct {
	name string
	key  string
	rows rows
	want scope.Kind
}

func (tc targetCase) run(t *testing.T) {
	held := &switched{}
	_, err := toggle.New(held, tc.rows).LockAction(invocation.Call{FolderKey: tc.key}, "")
	if !errors.Is(err, tc.rows.failure) {
		t.Fatalf("err = %v, want %v", err, tc.rows.failure)
	}
	var got scope.Kind
	if len(held.locked) == 1 {
		got = held.locked[0].Kind
	}
	if got != tc.want {
		t.Fatalf("locked = %+v, want kind %q", held.locked, tc.want)
	}
}

func TestLockTargetsTheRowByItsPath(t *testing.T) {
	path := "/work/wt"
	cases := []targetCase{
		{name: "detached branch with a path", key: "repo:/r/branch:b", rows: rows{path: &path}, want: scope.KindWorktree},
		{name: "branch without a path", key: "repo:/r/branch:b", want: scope.KindPlaceholder},
		{name: "unlisted row", key: "repo:/r/wt:/gone", rows: rows{path: &path}, want: scope.KindPlaceholder},
		{name: "repo home", key: "repo:/r", want: scope.KindRepo},
		{name: "listing fault", key: "repo:/r/branch:b", rows: rows{failure: errListing}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
