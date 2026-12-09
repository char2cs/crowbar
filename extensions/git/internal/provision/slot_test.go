package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type slotCase struct {
	name      string
	key       func(r *rig) string
	wantItems int
}

func (tc slotCase) run(t *testing.T) {
	r := newRig(t)
	items, err := r.service.Slot(guest.Call{FolderKey: tc.key(r)})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	requireEqual(t, len(items), tc.wantItems)
}

func TestSlotOffering(t *testing.T) {
	cases := []slotCase{
		{name: "repo row", key: func(r *rig) string { return r.repoKey() }, wantItems: 1},
		{
			name:      "worktree row",
			key:       func(r *rig) string { return testKeys{}.Worktree(r.repo.Dir(), r.repo.Dir()) },
			wantItems: 1,
		},
		{name: "space level offers nothing", key: func(*rig) string { return "" }},
		{name: "user folder offers nothing", key: func(*rig) string { return "user:folder" }},
		{
			name: "placeholder offers nothing",
			key:  func(r *rig) string { return repoPrefix + r.repo.Dir() + branchMark + "feat" },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSlotDetachedRowShowsNoBranch(t *testing.T) {
	r := newRig(t)
	r.repo.Git("checkout", "--quiet", "--detach")
	items, err := r.service.Slot(guest.Call{FolderKey: r.repoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	requireEqual(t, items[0].Footer.Fields[0].Kind.Options.Fixed[0].Label, "this worktree")
}

func TestSlotWithoutGitAccessStillOffersTheFooter(t *testing.T) {
	r := newRig(t)
	r.git.failure = guest.NeedsApproval("process:git")
	items, err := r.service.Slot(guest.Call{FolderKey: r.repoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	requireEqual(t, len(items), 1)
	requireEqual(t, len(r.log.messages), 1)
}
