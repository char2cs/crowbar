package perform_test

import (
	"strings"
	"testing"

	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type failureCase struct {
	name       string
	prepare    func(r *Rig)
	wantKind   problem.ErrorKind
	wantReason string
}

func (tc failureCase) run(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	tc.prepare(r)
	_, err := r.NewThread(r.Call(), NewBranchValues)
	RequireKind(t, err, tc.wantKind)
	RequireEqual(t, len(r.Host.Operations.Started()), 1)
	operation := r.Host.Operations.Started()[0]
	outcome, finished := operation.Result()
	RequireEqual(t, finished && !outcome.Succeeded && outcome.Text == tc.wantReason, true)
	folder := r.Folder(*operation.Folder())
	RequireEqual(t, folder.Spec.State.Phase, "failed")
	RequireEqual(t, folder.Spec.State.Detail, tc.wantReason)
	RequireEqual(t, *folder.Spec.ForThread, ThreadID)
	RequireEqual(t, strings.Join(offeredTo(folder), " "), "git.discard git.retry")
}

type unheld struct {
	ids []string
}

func (u *unheld) Set(
	_ string,
	items []rowaction.State,
) error {
	for _, item := range items {
		u.ids = append(u.ids, item.ID)
	}
	return nil
}

func (u *unheld) Check(
	string,
	scope.Operation,
) error {
	return nil
}

func (u *unheld) ResolveHolder(
	string,
	string,
) (
	checkout.Holder,
	error,
) {
	return checkout.Holder{Kind: checkout.Free}, nil
}

func (u *unheld) Root(string) (
	string,
	error,
) {
	return "", nil
}

func (u *unheld) Warn(string) {}

func offeredTo(folder domainfolder.Folder) []string {
	row := &unheld{}
	rowaction.New(row, row, row, row, row).Offer(rowaction.Facts{
		ID:     folder.ID,
		Key:    folder.Spec.Key,
		Branch: folder.Spec.Style.Label,
		Path:   *folder.Spec.Path,
		Phase:  record.Phase(folder.Spec.State.Phase),
		Detail: folder.Spec.State.Detail,
	})
	return row.ids
}

func TestNewThreadNewBranch(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	start := r.Head()
	result, err := r.NewThread(r.Call(), NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	allocations := r.Host.Folders.Allocations()
	RequireEqual(t, len(allocations), 1)
	RequireEqual(t, allocations[0].Hint, "feat-x")
	path := allocations[0].Path
	key := NewKeys().Worktree(r.Repo.Dir(), path)
	RequireEqual(t, FolderOf(t, result), key)

	folder := r.Folder(key)
	RequireEqual(t, folder.Spec.State.Phase, "ready")
	RequireEqual(t, *folder.Spec.Path, path)
	RequireEqual(t, *folder.Spec.Parent, r.RepoKey())
	RequireEqual(t, *folder.Spec.ForThread, ThreadID)
	RequireEqual(t, folder.Spec.Style.Label, FeatBranch)
	RequireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), FeatBranch)

	operations := r.Host.Operations.Started()
	RequireEqual(t, len(operations), 1)
	RequireEqual(t, operations[0].Kind(), "git.worktree-add")
	RequireEqual(t, *operations[0].Thread(), ThreadID)
	RequireEqual(t, *operations[0].Folder(), key)
	outcome, finished := operations[0].Result()
	RequireEqual(t, finished && outcome.Succeeded, true)
	saved, _ := operations[0].SavedState()
	RequireEqual(t, saved, `{"kind":"provision","branch":"`+FeatBranch+`","sha":"`+start+`"}`)
}

func TestNewThreadOnAWorktreeRowForksItsBranch(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("checkout", "--quiet", "-b", "base")
	r.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "base work")
	base := r.Repo.Git("rev-parse", "base")
	r.Repo.Git("checkout", "--quiet", MainBranch)
	baseWorktree := r.Path("base-wt")
	r.Repo.Git("worktree", "add", "--quiet", baseWorktree, "base")
	call := r.Call()
	call.FolderKey = NewKeys().Worktree(r.Repo.Dir(), baseWorktree)

	result, err := r.NewThread(call, NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(FolderOf(t, result))
	RequireEqual(t, r.Repo.Git("rev-parse", FeatBranch), base)
	RequireEqual(t, *folder.Spec.Parent, call.FolderKey)
	RequireEqual(t, strings.HasSuffix(*folder.Spec.Path, "feat-x.1"), true)
}

func TestNewThreadFailures(t *testing.T) {
	cases := []failureCase{
		{
			name:       "an existing branch fails the folder",
			prepare:    func(r *Rig) { r.Repo.Git("branch", FeatBranch) },
			wantKind:   problem.KindFailed,
			wantReason: "branch feat/x already exists",
		},
		{
			name: "a revoked grant is denied and fails the folder",
			prepare: func(r *Rig) {
				r.Worktrees.Git = &Exec{Exec: r.Git.Exec, Failure: problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}}
			},
			wantKind:   problem.KindNeedsApproval,
			wantReason: "needs approval",
		},
		{
			name: "any other failure carries its text",
			prepare: func(r *Rig) {
				r.Worktrees.Git = &Exec{Exec: r.Git.Exec, Failure: fault.NewError(fault.KindFailed, "disk full")}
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
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Git.Failure = problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}
	_, err := r.NewThread(r.Call(), NewBranchValues)
	RequireKind(t, err, problem.KindNeedsApproval)
	RequireEqual(t, len(r.Host.Operations.Started()), 0)
	RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}
