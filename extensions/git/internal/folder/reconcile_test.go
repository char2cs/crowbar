package folder_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type removalCase struct {
	name     string
	phase    record.Phase
	detached bool
	present  bool
	removed  bool
}

func TestReconcileRemovalsOnlyForReadyOrDetachedWithPathGone(t *testing.T) {
	tests := []removalCase{
		{"ready and gone", record.PhaseReady, false, false, true},
		{"detached and gone", record.PhaseFailed, true, false, true},
		{"ready and present", record.PhaseReady, false, true, false},
		{"busy and gone", record.PhaseBusy, false, false, false},
		{"failed and gone", record.PhaseFailed, false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runRemoval(t, test)
		})
	}
}

func runRemoval(
	t *testing.T,
	test removalCase,
) {
	t.Helper()
	w := newWorld()
	w.addRepo()
	key := owner.WorktreeKey(repoRoot, wtPath)
	stored := w.addWorktree(wtPath, "feat")
	stored.Spec.State = record.State{Phase: test.phase}
	stored.Detached = test.detached
	w.folders[key] = stored
	w.present[wtPath] = test.present
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.service().Reconcile(space))
	if got := len(w.removed) == 1; got != test.removed {
		t.Fatalf("removed = %v, want %v", w.removed, test.removed)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReconcileNeverAdoptsUnownedWorktrees(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.worktrees = []folderrepo.Worktree{{Path: "/elsewhere/user-made", Branch: "hack"}}
	requireNoError(t, w.service().Reconcile(space))
	if len(w.folders) != 1 {
		t.Fatalf("folders = %v", w.folders)
	}
}

func TestReconcileMissingGrantRemovesNothing(t *testing.T) {
	tests := []struct {
		name string
		set  func(w *world)
	}{
		{"process denied", func(w *world) { w.verifyErr = failure.DeniedError{Op: "process"} }},
		{"fs denied", func(w *world) { w.statErr = failure.DeniedError{Op: "fs"} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runDenied(t, test.set)
		})
	}
}

func runDenied(
	t *testing.T,
	deny func(w *world),
) {
	t.Helper()
	w := newWorld()
	w.addRepo()
	w.addWorktree(wtPath, "feat")
	w.present[wtPath] = false
	deny(w)
	requireNoError(t, w.service().Reconcile(space))
	if len(w.removed) != 0 {
		t.Fatalf("removed %v", w.removed)
	}
}

func TestReconcileNotARepositoryFailsRepoOnly(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	w.verifyErr = failure.NotRepositoryError{Dir: repoRoot}
	w.addWorktree(wtPath, "feat")
	w.present[wtPath] = false
	requireNoError(t, w.service().Reconcile(space))
	got := w.folders[repo.Spec.Key].Spec.State
	if got.Phase != record.PhaseFailed {
		t.Fatalf("state = %+v", got)
	}
	if got.Detail == "" {
		t.Fatal("failed without a reason")
	}
	if len(w.removed) != 0 {
		t.Fatalf("removed %v", w.removed)
	}
}

func TestReconcileRecoveredRepoReturnsToReady(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	repo.Spec.State = record.State{Phase: record.PhaseFailed, Detail: "not a git repository"}
	w.folders[repo.Spec.Key] = repo
	requireNoError(t, w.service().Reconcile(space))
	if got := w.folders[repo.Spec.Key].Spec.State.Phase; got != record.PhaseReady {
		t.Fatalf("phase = %v", got)
	}
}

func TestReconcileReportsOtherVerifyFailures(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.verifyErr = errors.New("boom")
	if err := w.service().Reconcile(space); err == nil {
		t.Fatal("want error")
	}
}

func TestReconcileLabelsFollowBranchAndLock(t *testing.T) {
	tests := []labelCase{
		{"unlocked", false, record.FontText, record.TitleFromThread},
		{"locked", true, record.FontMono, record.TitleFromLabel},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runLabel(t, test)
		})
	}
}

type labelCase struct {
	name      string
	locked    bool
	font      record.Font
	titleFrom record.TitleFrom
}

func runLabel(
	t *testing.T,
	test labelCase,
) {
	t.Helper()
	w := newWorld()
	w.addRepo()
	key := owner.WorktreeKey(repoRoot, wtPath)
	w.addWorktree(wtPath, "old")
	w.locked[key] = test.locked
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat/new"}}
	requireNoError(t, w.service().Reconcile(space))
	want := record.Style{Label: "feat/new", Font: test.font, TitleFrom: test.titleFrom}
	if got := w.folders[key].Spec.Style; got != want {
		t.Fatalf("style = %+v, want %+v", got, want)
	}
}

func TestReconcilePlaceholderLabelsFromKey(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := owner.BranchKey(repoRoot, "main")
	w.add(key, record.Spec{State: record.State{Phase: record.PhaseReady}})
	requireNoError(t, w.service().Reconcile(space))
	requireText(t, w.folders[key].Spec.Style.Label, "main")
}

func TestReconcileLeavesBusyFolderStyleAlone(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := owner.WorktreeKey(repoRoot, wtPath)
	stored := w.addWorktree(wtPath, "old")
	stored.Spec.State = record.State{Phase: record.PhaseBusy, Detail: "Creating worktree"}
	w.folders[key] = stored
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "new"}}
	requireNoError(t, w.service().Reconcile(space))
	requireText(t, w.folders[key].Spec.Style.Label, "old")
}

func TestReconcileIgnoresUserFolders(t *testing.T) {
	w := newWorld()
	w.add("user-folder", record.Spec{})
	requireNoError(t, w.service().Reconcile(space))
	if len(w.upserts) != 0 || len(w.removed) != 0 {
		t.Fatalf("touched user folder: %v %v", w.upserts, w.removed)
	}
}

func TestReconcileRepoTouchesOnlyThatRepository(t *testing.T) {
	w := newWorld()
	w.addRepo()
	otherRoot := "/work/other"
	otherWorktree := "/work/other-wt"
	w.present[otherRoot] = true
	other := w.add(owner.RepoKey(otherRoot), record.Spec{
		Path:  &otherRoot,
		State: record.State{Phase: record.PhaseReady},
	})
	w.folders[other.Spec.Key] = other
	path := otherWorktree
	w.folders[owner.WorktreeKey(otherRoot, otherWorktree)] = store.Stored{
		ID:  "other-wt#id",
		Rev: 1,
		Spec: record.Spec{
			Key:   owner.WorktreeKey(otherRoot, otherWorktree),
			Path:  &path,
			State: record.State{Phase: record.PhaseReady},
		},
	}
	w.present[otherWorktree] = false
	w.worktrees = []folderrepo.Worktree{}
	requireNoError(t, w.service().ReconcileRepo(space, owner.RepoKey(repoRoot)))
	if len(w.removed) != 0 {
		t.Fatalf("removed = %v", w.removed)
	}
	requireNoError(t, w.service().ReconcileRepo(space, owner.RepoKey(otherRoot)))
	if len(w.removed) != 1 {
		t.Fatalf("removed = %v", w.removed)
	}
}

func TestRefreshRepoFansOutToEveryWorktree(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	other := "/home/u/.crowbar/spaces/space-1/git/other.1"
	first := w.addWorktree(wtPath, "feat")
	second := w.addWorktree(other, "side")
	w.worktrees = []folderrepo.Worktree{
		{Path: wtPath, Branch: "feat-renamed"},
		{Path: other, Branch: "side"},
	}
	requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
	want := []string{repo.Spec.Key, first.Spec.Key, second.Spec.Key}
	slices.Sort(want)
	got := slices.Clone(w.refreshed)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("refreshed = %v, want %v", got, want)
	}
	if label := w.folders[first.Spec.Key].Spec.Style.Label; label != "feat-renamed" {
		t.Fatalf("label = %q", label)
	}
}

func TestRefreshWorktreeTouchesOnlyItself(t *testing.T) {
	w := newWorld()
	w.addRepo()
	first := w.addWorktree(wtPath, "feat")
	w.addWorktree("/other", "side")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.service().Refresh(space, first.Spec.Key))
	if !slices.Equal(w.refreshed, []string{first.Spec.Key}) {
		t.Fatalf("refreshed = %v", w.refreshed)
	}
}

func TestRefreshIgnoresForeignFolders(t *testing.T) {
	w := newWorld()
	w.add("user-folder", record.Spec{})
	requireNoError(t, w.service().Refresh(space, "user-folder"))
	if len(w.refreshed) != 0 {
		t.Fatalf("refreshed = %v", w.refreshed)
	}
}

func TestRefreshReupsertsLabelAfterBranchSwitch(t *testing.T) {
	w := newWorld()
	w.addRepo()
	stored := w.addWorktree(wtPath, "before")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "after"}}
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	if label := w.folders[stored.Spec.Key].Spec.Style.Label; label != "after" {
		t.Fatalf("label = %q", label)
	}
	before := len(w.upserts)
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	if len(w.upserts) != before {
		t.Fatal("unchanged label was upserted again")
	}
}
