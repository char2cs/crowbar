package integrate_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

func TestFolderViewListDescribesEveryFolder(t *testing.T) {
	r := newRig(t)
	r.setup()
	key, path := r.branch("feat", r.repoKey())
	placeholder := owner.BranchKey(r.repo.Dir(), "held")
	r.seed(placeholder, r.repoKey(), "")
	r.seed("user:1", key, "/somewhere")
	busy, _ := r.host.Folders.Find(spaceID, key)
	busy.Spec.State = folder.FolderState{Phase: folder.PhaseBusy}
	if _, err := r.host.Folders.Upsert(busy.Spec, nil); err != nil {
		t.Fatalf("busy: %v", err)
	}
	r.locks.refused[placeholder] = true
	listed, err := r.deps().Folders.List(spaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	byKey := map[string]integrate.Folder{}
	for _, entry := range listed {
		byKey[entry.Key] = entry
	}
	want := map[string]integrate.Folder{
		r.repoKey(): {Key: r.repoKey(), Kind: integrate.KindRepo, Root: r.repo.Dir(), Path: r.repo.Dir(), Branch: mainBranch},
		key:         {Key: key, Parent: r.repoKey(), Kind: integrate.KindWorktree, Root: r.repo.Dir(), Path: path, Branch: "feat", Busy: true},
		placeholder: {Key: placeholder, Parent: r.repoKey(), Kind: integrate.KindPlaceholder, Root: r.repo.Dir(), Branch: "held", Locked: true},
		"user:1":    {Key: "user:1", Parent: key, Kind: integrate.KindUser, Path: "/somewhere"},
	}
	requireEqual(t, len(byKey), len(want))
	for name, expected := range want {
		requireEqual(t, byKey[name], expected)
	}
}

type failureCase struct {
	name  string
	setup func(r *rig)
}

func (tc failureCase) run(t *testing.T) {
	r := newRig(t)
	tc.setup(r)
	if _, err := r.deps().Folders.List(spaceID); err == nil {
		t.Fatal("List ignored the failure")
	}
}

func TestFolderViewListReportsFailures(t *testing.T) {
	cases := []failureCase{
		{"host failure", func(r *rig) {
			r.setup()
			r.host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
		}},
		{"lock check failure", func(r *rig) {
			r.setup()
			r.locks.failure = errors.New("boom")
		}},
		{"worktrees that cannot be listed", func(r *rig) {
			r.seed(owner.RepoKey("/missing"), "", "/missing")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFolderViewSetStateAndMoveWriteTheHostFolder(t *testing.T) {
	r := newRig(t)
	r.setup()
	key, _ := r.branch("feat", "")
	folders := r.deps().Folders
	if err := folders.SetState(spaceID, key, integrate.State{Phase: integrate.PhaseBusy, Detail: "Merging"}); err != nil {
		t.Fatalf("SetState: %v", err)
	}
	if err := folders.Move(spaceID, key, r.repoKey()); err != nil {
		t.Fatalf("Move: %v", err)
	}
	stored, _ := r.host.Folders.Find(spaceID, key)
	requireEqual(t, [3]string{stored.Spec.State.Phase, stored.Spec.State.Detail, *stored.Spec.Parent}, [3]string{"busy", "Merging", r.repoKey()})
	if err := folders.Move(spaceID, "missing", r.repoKey()); err == nil {
		t.Fatal("Move of a missing folder succeeded")
	}
}
