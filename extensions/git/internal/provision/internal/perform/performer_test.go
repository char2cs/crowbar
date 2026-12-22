package perform_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

type failureCase struct {
	name       string
	prepare    func(r *rig.Rig)
	wantKind   problem.ErrorKind
	wantReason string
}

func (tc failureCase) run(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	tc.prepare(r)
	_, err := r.NewThread(r.Call(), rig.NewBranchValues)
	rig.RequireKind(t, err, tc.wantKind)
	rig.RequireEqual(t, len(r.Host.Operations.Started()), 1)
	operation := r.Host.Operations.Started()[0]
	outcome, finished := operation.Result()
	rig.RequireEqual(t, finished && !outcome.Succeeded && outcome.Text == tc.wantReason, true)
	folder := r.Folder(*operation.Folder())
	rig.RequireEqual(t, folder.Spec.State.Phase, "failed")
	rig.RequireEqual(t, folder.Spec.State.Detail, tc.wantReason)
	rig.RequireEqual(t, *folder.Spec.ForThread, rig.ThreadID)
}

func TestNewThreadNewBranch(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	start := r.Head()
	result, err := r.NewThread(r.Call(), rig.NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	allocations := r.Host.Folders.Allocations()
	rig.RequireEqual(t, len(allocations), 1)
	rig.RequireEqual(t, allocations[0].Hint, "feat-x")
	path := allocations[0].Path
	key := vcs.NewKeys().Worktree(r.Repo.Dir(), path)
	rig.RequireEqual(t, rig.FolderOf(t, result), key)

	folder := r.Folder(key)
	rig.RequireEqual(t, folder.Spec.State.Phase, "ready")
	rig.RequireEqual(t, *folder.Spec.Path, path)
	rig.RequireEqual(t, *folder.Spec.Parent, r.RepoKey())
	rig.RequireEqual(t, *folder.Spec.ForThread, rig.ThreadID)
	rig.RequireEqual(t, folder.Spec.Style.Label, rig.FeatBranch)
	rig.RequireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), rig.FeatBranch)

	operations := r.Host.Operations.Started()
	rig.RequireEqual(t, len(operations), 1)
	rig.RequireEqual(t, operations[0].Kind(), "git.worktree-add")
	rig.RequireEqual(t, *operations[0].Thread(), rig.ThreadID)
	rig.RequireEqual(t, *operations[0].Folder(), key)
	outcome, finished := operations[0].Result()
	rig.RequireEqual(t, finished && outcome.Succeeded, true)
	saved, _ := operations[0].SavedState()
	rig.RequireEqual(t, saved, `{"kind":"provision","branch":"`+rig.FeatBranch+`","sha":"`+start+`"}`)
}

func TestNewThreadOnAWorktreeRowForksItsBranch(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("checkout", "--quiet", "-b", "base")
	r.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "base work")
	base := r.Repo.Git("rev-parse", "base")
	r.Repo.Git("checkout", "--quiet", rig.MainBranch)
	baseWorktree := r.Path("base-wt")
	r.Repo.Git("worktree", "add", "--quiet", baseWorktree, "base")
	call := r.Call()
	call.FolderKey = vcs.NewKeys().Worktree(r.Repo.Dir(), baseWorktree)

	result, err := r.NewThread(call, rig.NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(rig.FolderOf(t, result))
	rig.RequireEqual(t, r.Repo.Git("rev-parse", rig.FeatBranch), base)
	rig.RequireEqual(t, *folder.Spec.Parent, call.FolderKey)
	rig.RequireEqual(t, strings.HasSuffix(*folder.Spec.Path, "feat-x.1"), true)
}

func TestNewThreadFailures(t *testing.T) {
	cases := []failureCase{
		{
			name:       "an existing branch fails the folder",
			prepare:    func(r *rig.Rig) { r.Repo.Git("branch", rig.FeatBranch) },
			wantKind:   problem.KindFailed,
			wantReason: "branch feat/x already exists",
		},
		{
			name: "a revoked grant is denied and fails the folder",
			prepare: func(r *rig.Rig) {
				r.Worktrees.Git = &vcs.Exec{Exec: r.Git.Exec, Failure: problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}}
			},
			wantKind:   problem.KindNeedsApproval,
			wantReason: "needs approval",
		},
		{
			name: "any other failure carries its text",
			prepare: func(r *rig.Rig) {
				r.Worktrees.Git = &vcs.Exec{Exec: r.Git.Exec, Failure: fault.NewError(fault.KindFailed, "disk full")}
			},
			wantKind:   problem.KindFailed,
			wantReason: "failed: disk full",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadDeniedBeforeAnyFolderLeavesNothing(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Git.Failure = problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}
	_, err := r.NewThread(r.Call(), rig.NewBranchValues)
	rig.RequireKind(t, err, problem.KindNeedsApproval)
	rig.RequireEqual(t, len(r.Host.Operations.Started()), 0)
	rig.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}
