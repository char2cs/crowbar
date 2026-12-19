package provision_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type failureCase struct {
	name       string
	prepare    func(r *rig)
	wantKind   guest.ErrorKind
	wantReason string
}

func (tc failureCase) run(t *testing.T) {
	r := newRig(t)
	tc.prepare(r)
	_, err := r.service.NewThread(r.call(), newBranchValues)
	requireKind(t, err, tc.wantKind)
	requireEqual(t, len(r.host.Operations.Started()), 1)
	operation := r.host.Operations.Started()[0]
	outcome, finished := operation.Result()
	requireEqual(t, finished && !outcome.Succeeded && outcome.Text == tc.wantReason, true)
	folder := r.folder(*operation.Folder())
	requireEqual(t, folder.Spec.State.Phase, "failed")
	requireEqual(t, folder.Spec.State.Detail, tc.wantReason)
	requireEqual(t, *folder.Spec.ForThread, threadID)
}

func TestNewThreadNewBranch(t *testing.T) {
	r := newRig(t)
	start := r.head()
	result, err := r.service.NewThread(r.call(), newBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	allocations := r.host.Folders.Allocations()
	requireEqual(t, len(allocations), 1)
	requireEqual(t, allocations[0].Hint, "feat-x")
	path := allocations[0].Path
	key := testKeys{}.Worktree(r.repo.Dir(), path)
	requireEqual(t, folderOf(t, result), key)

	folder := r.folder(key)
	requireEqual(t, folder.Spec.State.Phase, "ready")
	requireEqual(t, *folder.Spec.Path, path)
	requireEqual(t, *folder.Spec.Parent, r.repoKey())
	requireEqual(t, *folder.Spec.ForThread, threadID)
	requireEqual(t, folder.Spec.Style.Label, featBranch)
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), featBranch)

	operations := r.host.Operations.Started()
	requireEqual(t, len(operations), 1)
	requireEqual(t, operations[0].Kind(), "git.worktree-add")
	requireEqual(t, *operations[0].Thread(), threadID)
	requireEqual(t, *operations[0].Folder(), key)
	outcome, finished := operations[0].Result()
	requireEqual(t, finished && outcome.Succeeded, true)
	saved, _ := operations[0].SavedState()
	requireEqual(t, saved, `{"kind":"provision","branch":"`+featBranch+`","sha":"`+start+`"}`)
}

func TestNewThreadOnAWorktreeRowForksItsBranch(t *testing.T) {
	r := newRig(t)
	r.repo.Git("checkout", "--quiet", "-b", "base")
	r.repo.Git("commit", "--quiet", "--allow-empty", "-m", "base work")
	base := r.repo.Git("rev-parse", "base")
	r.repo.Git("checkout", "--quiet", mainBranch)
	baseWorktree := r.path("base-wt")
	r.repo.Git("worktree", "add", "--quiet", baseWorktree, "base")
	call := r.call()
	call.FolderKey = testKeys{}.Worktree(r.repo.Dir(), baseWorktree)

	result, err := r.service.NewThread(call, newBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.folder(folderOf(t, result))
	requireEqual(t, r.repo.Git("rev-parse", featBranch), base)
	requireEqual(t, *folder.Spec.Parent, call.FolderKey)
	requireEqual(t, strings.HasSuffix(*folder.Spec.Path, "feat-x.1"), true)
}

func TestNewThreadFailures(t *testing.T) {
	cases := []failureCase{
		{
			name:       "an existing branch fails the folder",
			prepare:    func(r *rig) { r.repo.Git("branch", featBranch) },
			wantKind:   guest.KindFailed,
			wantReason: "branch feat/x already exists",
		},
		{
			name: "a revoked grant is denied and fails the folder",
			prepare: func(r *rig) {
				r.worktrees.git = &execGit{exec: r.git.exec, failure: guest.NeedsApproval("process:git")}
			},
			wantKind:   guest.KindNeedsApproval,
			wantReason: "needs approval",
		},
		{
			name: "any other failure carries its text",
			prepare: func(r *rig) {
				r.worktrees.git = &execGit{exec: r.git.exec, failure: fault.NewError(fault.KindFailed, "disk full")}
			},
			wantKind:   guest.KindFailed,
			wantReason: "failed: disk full",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadDeniedBeforeAnyFolderLeavesNothing(t *testing.T) {
	r := newRig(t)
	r.git.failure = guest.NeedsApproval("process:git")
	_, err := r.service.NewThread(r.call(), newBranchValues)
	requireKind(t, err, guest.KindNeedsApproval)
	requireEqual(t, len(r.host.Operations.Started()), 0)
	requireEqual(t, len(r.host.Folders.Allocations()), 0)
}
