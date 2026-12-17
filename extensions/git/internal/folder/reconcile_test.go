package folder_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type removalCase struct {
	name     string
	phase    folder.Phase
	detached bool
	present  bool
	removed  bool
}

func TestReconcileRemovalsOnlyForReadyOrDetachedWithPathGone(t *testing.T) {
	tests := []removalCase{
		{"ready and gone", folder.PhaseReady, false, false, true},
		{"detached and gone", folder.PhaseFailed, true, false, true},
		{"ready and present", folder.PhaseReady, false, true, false},
		{"busy and gone", folder.PhaseBusy, false, false, false},
		{"failed and gone", folder.PhaseFailed, false, false, false},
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
	key := folder.WorktreeKey(repoRoot, wtPath)
	stored := w.addWorktree(wtPath, "feat")
	stored.Spec.State = folder.State{Phase: test.phase}
	stored.Detached = test.detached
	w.folders[key] = stored
	w.present[wtPath] = test.present
	w.worktrees = []folder.Worktree{{Path: wtPath, Branch: "feat"}}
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
	w.worktrees = []folder.Worktree{{Path: "/elsewhere/user-made", Branch: "hack"}}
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
		{"process denied", func(w *world) { w.verifyErr = folder.DeniedError{Op: "process"} }},
		{"fs denied", func(w *world) { w.statErr = folder.DeniedError{Op: "fs"} }},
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
	w.verifyErr = folder.NotRepositoryError{Dir: repoRoot}
	w.addWorktree(wtPath, "feat")
	w.present[wtPath] = false
	requireNoError(t, w.service().Reconcile(space))
	got := w.folders[repo.Spec.Key].Spec.State
	if got.Phase != folder.PhaseFailed {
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
	repo.Spec.State = folder.State{Phase: folder.PhaseFailed, Detail: "not a git repository"}
	w.folders[repo.Spec.Key] = repo
	requireNoError(t, w.service().Reconcile(space))
	if got := w.folders[repo.Spec.Key].Spec.State.Phase; got != folder.PhaseReady {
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
		{"unlocked", false, folder.FontText, folder.TitleFromThread},
		{"locked", true, folder.FontMono, folder.TitleFromLabel},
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
	font      folder.Font
	titleFrom folder.TitleFrom
}

func runLabel(
	t *testing.T,
	test labelCase,
) {
	t.Helper()
	w := newWorld()
	w.addRepo()
	key := folder.WorktreeKey(repoRoot, wtPath)
	w.addWorktree(wtPath, "old")
	w.locked[key] = test.locked
	w.worktrees = []folder.Worktree{{Path: wtPath, Branch: "feat/new"}}
	requireNoError(t, w.service().Reconcile(space))
	want := folder.Style{Label: "feat/new", Font: test.font, TitleFrom: test.titleFrom}
	if got := w.folders[key].Spec.Style; got != want {
		t.Fatalf("style = %+v, want %+v", got, want)
	}
}

func TestReconcilePlaceholderLabelsFromKey(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := folder.BranchKey(repoRoot, "main")
	w.add(key, folder.Spec{State: folder.State{Phase: folder.PhaseReady}})
	requireNoError(t, w.service().Reconcile(space))
	requireText(t, w.folders[key].Spec.Style.Label, "main")
}

func TestReconcileLeavesBusyFolderStyleAlone(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := folder.WorktreeKey(repoRoot, wtPath)
	stored := w.addWorktree(wtPath, "old")
	stored.Spec.State = folder.State{Phase: folder.PhaseBusy, Detail: "Creating worktree"}
	w.folders[key] = stored
	w.worktrees = []folder.Worktree{{Path: wtPath, Branch: "new"}}
	requireNoError(t, w.service().Reconcile(space))
	requireText(t, w.folders[key].Spec.Style.Label, "old")
}

func TestReconcileIgnoresUserFolders(t *testing.T) {
	w := newWorld()
	w.add("user-folder", folder.Spec{})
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
	other := w.add(folder.RepoKey(otherRoot), folder.Spec{
		Path:  &otherRoot,
		State: folder.State{Phase: folder.PhaseReady},
	})
	w.folders[other.Spec.Key] = other
	path := otherWorktree
	w.folders[folder.WorktreeKey(otherRoot, otherWorktree)] = folder.Stored{
		ID:  "other-wt#id",
		Rev: 1,
		Spec: folder.Spec{
			Key:   folder.WorktreeKey(otherRoot, otherWorktree),
			Path:  &path,
			State: folder.State{Phase: folder.PhaseReady},
		},
	}
	w.present[otherWorktree] = false
	w.worktrees = []folder.Worktree{}
	requireNoError(t, w.service().ReconcileRepo(space, folder.RepoKey(repoRoot)))
	if len(w.removed) != 0 {
		t.Fatalf("removed = %v", w.removed)
	}
	requireNoError(t, w.service().ReconcileRepo(space, folder.RepoKey(otherRoot)))
	if len(w.removed) != 1 {
		t.Fatalf("removed = %v", w.removed)
	}
}
