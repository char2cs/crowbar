package preview_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/rootfix"
)

type slotCase struct {
	name      string
	Key       func(r *rootfix.Rig) string
	wantItems int
}

func (tc slotCase) run(t *testing.T) {
	r := rootfix.NewRig(t)
	items, err := r.Service.Slot(invocation.Call{FolderKey: tc.Key(r)})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	rootfix.RequireEqual(t, len(items), tc.wantItems)
}

func TestSlotOffering(t *testing.T) {
	cases := []slotCase{
		{name: "repo row", Key: func(r *rootfix.Rig) string { return r.RepoKey() }, wantItems: 1},
		{
			name:      "worktree row",
			Key:       func(r *rootfix.Rig) string { return rootfix.TestKeys{}.Worktree(r.Repo.Dir(), r.Repo.Dir()) },
			wantItems: 1,
		},
		{name: "space level offers nothing", Key: func(*rootfix.Rig) string { return "" }},
		{name: "user folder offers nothing", Key: func(*rootfix.Rig) string { return "user:folder" }},
		{
			name: "placeholder offers nothing",
			Key:  func(r *rootfix.Rig) string { return rootfix.RepoPrefix + r.Repo.Dir() + rootfix.BranchMark + "feat" },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSlotDetachedRowShowsNoBranch(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Repo.Git("checkout", "--quiet", "--detach")
	items, err := r.Service.Slot(invocation.Call{FolderKey: r.RepoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	rootfix.RequireEqual(t, items[0].Footer.Fields[0].Kind.Options.Fixed[0].Label, "this worktree")
}

func TestSlotWithoutGitAccessStillOffersTheFooter(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Git.Failure = problem.NeedsApproval("process:git")
	items, err := r.Service.Slot(invocation.Call{FolderKey: r.RepoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	rootfix.RequireEqual(t, len(items), 1)
	rootfix.RequireEqual(t, len(r.Log.Messages), 1)
}
