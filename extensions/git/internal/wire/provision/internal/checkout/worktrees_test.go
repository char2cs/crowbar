package checkout_test

import (
	"errors"
	"reflect"
	"testing"

	lineage "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

type checkoutCall struct {
	name   string
	args   []string
	parent checkout.Parent
}

type recordingCheckouts struct {
	calls   []checkoutCall
	failure error
}

func (c *recordingCheckouts) Create(
	repo string,
	path string,
	branch string,
	parent checkout.Parent,
) (
	added checkout.Added,
	err error,
) {
	c.calls = append(c.calls, checkoutCall{name: "create", args: []string{repo, path, branch}, parent: parent})
	return checkout.Added{}, c.failure
}

func (c *recordingCheckouts) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) (
	added checkout.Added,
	err error,
) {
	c.calls = append(c.calls, checkoutCall{name: "add-branch", args: []string{repo, path, branch, start}})
	return checkout.Added{}, c.failure
}

func (c *recordingCheckouts) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added checkout.Added,
	err error,
) {
	c.calls = append(c.calls, checkoutCall{name: "add-existing", args: []string{repo, path, branch}})
	return checkout.Added{}, c.failure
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
		{name: "create", args: []string{"/r", "/p", "b"}, parent: checkout.Parent{Branch: "dev", Worktree: "/work/wt"}},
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

func (c *recordingCheckouts) ResolveHolder(
	repo string,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	return checkout.Holder{Kind: checkout.HeldByHome, Path: repo + "@" + branch}, c.failure
}

type holderCase struct {
	name    string
	failure error
}

func (tc holderCase) run(t *testing.T) {
	source := &recordingCheckouts{failure: tc.failure}
	holder, err := wire.NewDeps(wire.Ports{Checkouts: source}).Worktrees.ResolveHolder("/repo", "feat")
	if !errors.Is(err, tc.failure) || holder.Path != "/repo@feat" {
		t.Fatalf("holder = %+v, %v", holder, err)
	}
}

func TestWorktreesResolveTheHolder(t *testing.T) {
	cases := []holderCase{
		{name: "resolved"},
		{name: "failing", failure: errors.New("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
