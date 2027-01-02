package origin_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/origin"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

const root = "/work/app"

type rows struct {
	stored  []store.Entry
	failure error
}

func (r rows) List(string) (
	folders []store.Entry,
	err error,
) {
	return r.stored, r.failure
}

type mainline struct{}

func (mainline) DefaultBranch(string) string {
	return "main"
}

type tips struct{}

func (tips) ParentStart(
	repo string,
	parent checkout.Parent,
) string {
	return repo + "@" + parent.Branch
}

type parentCase struct {
	name string
	keys []store.Entry
	want string
}

func (tc parentCase) run(t *testing.T) {
	got, err := origin.New(rows{stored: tc.keys}, mainline{}, tips{}).Parent("space", root)
	if err != nil || got != tc.want {
		t.Fatalf("Parent = %q, %v; want %q", got, err, tc.want)
	}
}

func TestParentIsTheRowOfTheDefaultBranch(t *testing.T) {
	repo := store.Entry{Spec: record.Spec{Key: owner.RepoKey(root)}}
	home := store.Entry{Spec: record.Spec{Key: owner.BranchKey(root, "main")}}
	checkedOut := store.Entry{Spec: record.Spec{Key: owner.WorktreeKey(root, "/wt"), Style: record.Style{Label: "main"}}}
	elsewhere := store.Entry{Spec: record.Spec{Key: owner.BranchKey("/work/web", "main")}}
	tests := []parentCase{
		{name: "held by the home checkout", keys: []store.Entry{repo, home}, want: home.Spec.Key},
		{name: "in a worktree of its own", keys: []store.Entry{repo, checkedOut}, want: checkedOut.Spec.Key},
		{name: "without a row", keys: []store.Entry{elsewhere, repo}, want: repo.Spec.Key},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestParentReportsRowsThatCannotBeListed(t *testing.T) {
	if _, err := origin.New(rows{failure: errors.New("no list")}, mainline{}, tips{}).Parent("space", root); err == nil {
		t.Fatal("Parent should report the failure")
	}
}

func TestStartIsTheTipOfTheDefaultBranch(t *testing.T) {
	if got := origin.New(rows{}, mainline{}, tips{}).Start(root); got != root+"@main" {
		t.Fatalf("Start = %q", got)
	}
}
