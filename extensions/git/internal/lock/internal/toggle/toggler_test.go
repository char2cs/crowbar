package toggle_test

import (
	"errors"
	"slices"
	"testing"

	folderrecord "github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

var errListing = errors.New("listing")

type switched struct {
	locked  []site.Folder
	refusal error
}

func (s *switched) Lock(folder site.Folder) error {
	s.locked = append(s.locked, folder)
	return s.refusal
}

func (s *switched) Unlock(site.Folder) error {
	return s.refusal
}

type offered struct {
	rows []string
}

func (o *offered) Offer(
	space string,
	stored store.Entry,
) {
	o.rows = append(o.rows, space+" "+stored.Spec.Key)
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
	_, err := toggle.New(held, tc.rows, &offered{}).LockAction(invocation.Call{FolderKey: tc.key}, "")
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
	path, empty := "/work/wt", ""
	cases := []targetCase{
		{name: "detached branch with a path", key: "repo:/r/branch:b", rows: rows{path: &path}, want: scope.KindWorktree},
		{name: "branch without a path", key: "repo:/r/branch:b", want: scope.KindPlaceholder},
		{name: "branch with an empty path", key: "repo:/r/branch:b", rows: rows{path: &empty}, want: scope.KindPlaceholder},
		{name: "unlisted row", key: "repo:/r/wt:/gone", rows: rows{path: &path}, want: scope.KindPlaceholder},
		{name: "repo home", key: "repo:/r", want: scope.KindRepo},
		{name: "listing fault", key: "repo:/r/branch:b", rows: rows{failure: errListing}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type offerCase struct {
	name    string
	key     string
	refusal error
	want    []string
}

func (tc offerCase) run(t *testing.T) {
	seen := &offered{}
	toggler := toggle.New(&switched{refusal: tc.refusal}, rows{}, seen)
	call := invocation.Call{SpaceID: "s1", FolderKey: tc.key}
	for _, act := range []route.ActionFunc{toggler.LockAction, toggler.UnlockAction} {
		if _, err := act(call, ""); (err != nil) != (tc.refusal != nil) {
			t.Fatalf("err = %v", err)
		}
	}
	if !slices.Equal(seen.rows, tc.want) {
		t.Fatalf("offered = %v, want %v", seen.rows, tc.want)
	}
}

func TestLockAndUnlockOfferTheRowAgain(t *testing.T) {
	cases := []offerCase{
		{name: "switched", key: "repo:/r/branch:b", want: []string{"s1 repo:/r/branch:b", "s1 repo:/r/branch:b"}},
		{name: "a failed change still offers what the record says", key: "repo:/r/branch:b", refusal: errListing, want: []string{"s1 repo:/r/branch:b", "s1 repo:/r/branch:b"}},
		{name: "unlisted row", key: "repo:/r/wt:/gone"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
