package perform_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/spawnfix"
)

type failureCase struct {
	name       string
	prepare    func(r *rootfix.Rig)
	wantKind   problem.ErrorKind
	wantReason string
}

func (tc failureCase) run(t *testing.T) {
	r := rootfix.NewRig(t)
	tc.prepare(r)
	_, err := r.Service.NewThread(r.Call(), spawnfix.NewBranchValues)
	rootfix.RequireKind(t, err, tc.wantKind)
	rootfix.RequireEqual(t, len(r.Host.Operations.Started()), 1)
	operation := r.Host.Operations.Started()[0]
	outcome, finished := operation.Result()
	rootfix.RequireEqual(t, finished && !outcome.Succeeded && outcome.Text == tc.wantReason, true)
	folder := r.Folder(*operation.Folder())
	rootfix.RequireEqual(t, folder.Spec.State.Phase, "failed")
	rootfix.RequireEqual(t, folder.Spec.State.Detail, tc.wantReason)
	rootfix.RequireEqual(t, *folder.Spec.ForThread, rootfix.ThreadID)
}

func TestNewThreadNewBranch(t *testing.T) {
	r := rootfix.NewRig(t)
	start := r.Head()
	result, err := r.Service.NewThread(r.Call(), spawnfix.NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	allocations := r.Host.Folders.Allocations()
	rootfix.RequireEqual(t, len(allocations), 1)
	rootfix.RequireEqual(t, allocations[0].Hint, "feat-x")
	path := allocations[0].Path
	key := rootfix.TestKeys{}.Worktree(r.Repo.Dir(), path)
	rootfix.RequireEqual(t, rootfix.FolderOf(t, result), key)

	folder := r.Folder(key)
	rootfix.RequireEqual(t, folder.Spec.State.Phase, "ready")
	rootfix.RequireEqual(t, *folder.Spec.Path, path)
	rootfix.RequireEqual(t, *folder.Spec.Parent, r.RepoKey())
	rootfix.RequireEqual(t, *folder.Spec.ForThread, rootfix.ThreadID)
	rootfix.RequireEqual(t, folder.Spec.Style.Label, spawnfix.FeatBranch)
	rootfix.RequireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), spawnfix.FeatBranch)

	operations := r.Host.Operations.Started()
	rootfix.RequireEqual(t, len(operations), 1)
	rootfix.RequireEqual(t, operations[0].Kind(), "git.worktree-add")
	rootfix.RequireEqual(t, *operations[0].Thread(), rootfix.ThreadID)
	rootfix.RequireEqual(t, *operations[0].Folder(), key)
	outcome, finished := operations[0].Result()
	rootfix.RequireEqual(t, finished && outcome.Succeeded, true)
	saved, _ := operations[0].SavedState()
	rootfix.RequireEqual(t, saved, `{"kind":"provision","branch":"`+spawnfix.FeatBranch+`","sha":"`+start+`"}`)
}

func TestNewThreadOnAWorktreeRowForksItsBranch(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Repo.Git("checkout", "--quiet", "-b", "base")
	r.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "base work")
	base := r.Repo.Git("rev-parse", "base")
	r.Repo.Git("checkout", "--quiet", rootfix.MainBranch)
	baseWorktree := r.Path("base-wt")
	r.Repo.Git("worktree", "add", "--quiet", baseWorktree, "base")
	call := r.Call()
	call.FolderKey = rootfix.TestKeys{}.Worktree(r.Repo.Dir(), baseWorktree)

	result, err := r.Service.NewThread(call, spawnfix.NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(rootfix.FolderOf(t, result))
	rootfix.RequireEqual(t, r.Repo.Git("rev-parse", spawnfix.FeatBranch), base)
	rootfix.RequireEqual(t, *folder.Spec.Parent, call.FolderKey)
	rootfix.RequireEqual(t, strings.HasSuffix(*folder.Spec.Path, "feat-x.1"), true)
}

func TestNewThreadFailures(t *testing.T) {
	cases := []failureCase{
		{
			name:       "an existing branch fails the folder",
			prepare:    func(r *rootfix.Rig) { r.Repo.Git("branch", spawnfix.FeatBranch) },
			wantKind:   problem.KindFailed,
			wantReason: "branch feat/x already exists",
		},
		{
			name: "a revoked grant is denied and fails the folder",
			prepare: func(r *rootfix.Rig) {
				r.Worktrees.Git = &rootfix.ExecGit{Exec: r.Git.Exec, Failure: problem.NeedsApproval("process:git")}
			},
			wantKind:   problem.KindNeedsApproval,
			wantReason: "needs approval",
		},
		{
			name: "any other failure carries its text",
			prepare: func(r *rootfix.Rig) {
				r.Worktrees.Git = &rootfix.ExecGit{Exec: r.Git.Exec, Failure: fault.NewError(fault.KindFailed, "disk full")}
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
	r := rootfix.NewRig(t)
	r.Git.Failure = problem.NeedsApproval("process:git")
	_, err := r.Service.NewThread(r.Call(), spawnfix.NewBranchValues)
	rootfix.RequireKind(t, err, problem.KindNeedsApproval)
	rootfix.RequireEqual(t, len(r.Host.Operations.Started()), 0)
	rootfix.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}
