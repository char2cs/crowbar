package provision_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type checkoutCall struct {
	name   string
	args   []string
	parent worktree.Parent
}

type recordingCheckouts struct {
	calls   []checkoutCall
	failure error
}

func (c *recordingCheckouts) Create(
	repo string,
	path string,
	branch string,
	parent worktree.Parent,
) (
	added worktree.Added,
	err error,
) {
	c.calls = append(c.calls, checkoutCall{name: "create", args: []string{repo, path, branch}, parent: parent})
	return worktree.Added{}, c.failure
}

func (c *recordingCheckouts) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) (
	added worktree.Added,
	err error,
) {
	c.calls = append(c.calls, checkoutCall{name: "add-branch", args: []string{repo, path, branch, start}})
	return worktree.Added{}, c.failure
}

func (c *recordingCheckouts) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added worktree.Added,
	err error,
) {
	c.calls = append(c.calls, checkoutCall{name: "add-existing", args: []string{repo, path, branch}})
	return worktree.Added{}, c.failure
}

func TestWorktreesForwardEachCheckout(t *testing.T) {
	checkouts := &recordingCheckouts{}
	worktrees := wire.NewDeps(wire.Ports{Checkouts: checkouts}).Worktrees
	parent := lineage.Parent{Branch: "dev", Worktree: "/work/wt"}
	for _, err := range []error{
		worktrees.Create("/r", "/p", "b", parent),
		worktrees.AddBranch("/r", "/p", "b", "start"),
		worktrees.AddExisting("/r", "/p", "b"),
	} {
		if err != nil {
			t.Fatalf("checkout: %v", err)
		}
	}
	want := []checkoutCall{
		{name: "create", args: []string{"/r", "/p", "b"}, parent: worktree.Parent{Branch: "dev", Worktree: "/work/wt"}},
		{name: "add-branch", args: []string{"/r", "/p", "b", "start"}},
		{name: "add-existing", args: []string{"/r", "/p", "b"}},
	}
	if !reflect.DeepEqual(checkouts.calls, want) {
		t.Fatalf("calls = %+v, want %+v", checkouts.calls, want)
	}
}

func TestWorktreesReturnCheckoutFailures(t *testing.T) {
	boom := errors.New("boom")
	worktrees := wire.NewDeps(wire.Ports{Checkouts: &recordingCheckouts{failure: boom}}).Worktrees
	for name, err := range map[string]error{
		"create":       worktrees.Create("/r", "/p", "b", lineage.Parent{}),
		"add branch":   worktrees.AddBranch("/r", "/p", "b", "s"),
		"add existing": worktrees.AddExisting("/r", "/p", "b"),
	} {
		if !errors.Is(err, boom) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}
