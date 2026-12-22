package preview_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type slotCase struct {
	name      string
	Key       func(r *Rig) string
	wantItems int
}

func (tc slotCase) run(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	items, err := r.Slot(invocation.Call{FolderKey: tc.Key(r)})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	RequireEqual(t, len(items), tc.wantItems)
}

func TestSlotOffering(t *testing.T) {
	cases := []slotCase{
		{name: "repo row", Key: func(r *Rig) string { return r.RepoKey() }, wantItems: 1},
		{
			name:      "worktree row",
			Key:       func(r *Rig) string { return NewKeys().Worktree(r.Repo.Dir(), r.Repo.Dir()) },
			wantItems: 1,
		},
		{name: "space level offers nothing", Key: func(*Rig) string { return "" }},
		{name: "user folder offers nothing", Key: func(*Rig) string { return "user:folder" }},
		{
			name: "placeholder offers nothing",
			Key:  func(r *Rig) string { return RepoPrefix + r.Repo.Dir() + BranchMark + "feat" },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSlotDetachedRowShowsNoBranch(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("checkout", "--quiet", "--detach")
	items, err := r.Slot(invocation.Call{FolderKey: r.RepoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	RequireEqual(t, items[0].Footer.Fields[0].Kind.Options.Fixed[0].Label, "this worktree")
}

func TestSlotWithoutGitAccessStillOffersTheFooter(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Git.Failure = problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}
	items, err := r.Slot(invocation.Call{FolderKey: r.RepoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	RequireEqual(t, len(items), 1)
	RequireEqual(t, len(r.Log.Messages), 1)
}
