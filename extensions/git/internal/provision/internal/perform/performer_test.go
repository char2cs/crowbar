package perform_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/provisiongit"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	worktreefault "github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

type failureCase struct {
	name       string
	prepare    func(r *provisionrig.Rig)
	wantKind   problem.ErrorKind
	wantReason string
}

func (tc failureCase) run(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	tc.prepare(r)
	_, err := newThread(r, r.Call())
	provisionrig.RequireKind(t, err, tc.wantKind)
	assertion.RequireEqual(t, len(r.Host.Operations.Started()), 1)
	operation := r.Host.Operations.Started()[0]
	outcome, finished := operation.Result()
	assertion.RequireEqual(t, finished && !outcome.Succeeded && outcome.Text == tc.wantReason, true)
	folder := r.Folder(*operation.Folder())
	assertion.RequireEqual(t, folder.Spec.State.Phase, "failed")
	assertion.RequireEqual(t, folder.Spec.State.Detail, tc.wantReason)
	assertion.RequireEqual(t, *folder.Spec.ForThread, provisionrig.ThreadID)
	assertion.RequireEqual(t, strings.Join(offeredTo(folder), " "), "git.discard git.retry")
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

func (u *unheld) HolderIn(
	string,
	[]checkout.Entry,
	string,
) (
	checkout.Holder,
	error,
) {
	return checkout.Holder{Kind: checkout.Free}, nil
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
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	start := r.Head()
	result, err := newThread(r, r.Call())
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	allocations := r.Host.Folders.Allocations()
	assertion.RequireEqual(t, len(allocations), 1)
	assertion.RequireEqual(t, allocations[0].Hint, "feat-x")
	path := allocations[0].Path
	key := provisiongit.NewKeys().Worktree(r.Repo.Dir(), path)
	assertion.RequireEqual(t, provisionrig.FolderOf(t, result), key)

	folder := r.Folder(key)
	assertion.RequireEqual(t, folder.Spec.State.Phase, "ready")
	assertion.RequireEqual(t, *folder.Spec.Path, path)
	assertion.RequireEqual(t, *folder.Spec.Parent, r.RepoKey())
	assertion.RequireEqual(t, *folder.Spec.ForThread, provisionrig.ThreadID)
	assertion.RequireEqual(t, folder.Spec.Style.Label, provisionrig.FeatBranch)
	assertion.RequireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), provisionrig.FeatBranch)

	operations := r.Host.Operations.Started()
	assertion.RequireEqual(t, len(operations), 1)
	assertion.RequireEqual(t, operations[0].Kind(), "git.worktree-add")
	assertion.RequireEqual(t, *operations[0].Thread(), provisionrig.ThreadID)
	assertion.RequireEqual(t, *operations[0].Folder(), key)
	outcome, finished := operations[0].Result()
	assertion.RequireEqual(t, finished && outcome.Succeeded, true)
	saved, _ := operations[0].SavedState()
	assertion.RequireEqual(t, saved, `{"kind":"provision","branch":"`+provisionrig.FeatBranch+`","sha":"`+start+`"}`)
}

func TestNewThreadOnAWorktreeRowForksItsBranch(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("checkout", "--quiet", "-b", "base")
	r.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "base work")
	base := r.Repo.Git("rev-parse", "base")
	r.Repo.Git("checkout", "--quiet", provisionrig.MainBranch)
	baseWorktree := r.Path("base-wt")
	r.Repo.Git("worktree", "add", "--quiet", baseWorktree, "base")
	call := r.Call()
	call.FolderKey = provisiongit.NewKeys().Worktree(r.Repo.Dir(), baseWorktree)

	result, err := newThread(r, call)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(provisionrig.FolderOf(t, result))
	assertion.RequireEqual(t, r.Repo.Git("rev-parse", provisionrig.FeatBranch), base)
	assertion.RequireEqual(t, *folder.Spec.Parent, call.FolderKey)
	assertion.RequireEqual(t, strings.HasSuffix(*folder.Spec.Path, "feat-x.1"), true)
}

func TestNewThreadFailures(t *testing.T) {
	cases := []failureCase{
		{
			name:       "an existing branch fails the folder",
			prepare:    func(r *provisionrig.Rig) { r.Repo.Git("branch", provisionrig.FeatBranch) },
			wantKind:   problem.KindFailed,
			wantReason: "branch feat/x already exists",
		},
		{
			name: "a taken name the worktrees report fails the folder",
			prepare: func(r *provisionrig.Rig) {
				taken := &worktreefault.BranchExistsError{Branch: provisionrig.FeatBranch, Cause: errors.New("case")}
				r.Worktrees.Git = &provisiongit.Exec{Exec: r.Git.Exec, Failure: taken}
			},
			wantKind:   problem.KindFailed,
			wantReason: "branch feat/x already exists",
		},
		{
			name:       "a branch with no commits says so",
			prepare:    func(r *provisionrig.Rig) { r.Repo.Git("checkout", "--quiet", "--orphan", "empty") },
			wantKind:   problem.KindFailed,
			wantReason: "empty has no commit to branch from. Commit there first, then try again.",
		},
		{
			name: "a revoked grant is denied and fails the folder",
			prepare: func(r *provisionrig.Rig) {
				r.Worktrees.Git = &provisiongit.Exec{Exec: r.Git.Exec, Failure: problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}}
			},
			wantKind:   problem.KindNeedsApproval,
			wantReason: "needs approval",
		},
		{
			name: "any other failure carries its text",
			prepare: func(r *provisionrig.Rig) {
				r.Worktrees.Git = &provisiongit.Exec{Exec: r.Git.Exec, Failure: problem.Failed("disk full")}
			},
			wantKind:   problem.KindFailed,
			wantReason: "disk full",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadDeniedBeforeAnyFolderLeavesNothing(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Git.Failure = problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}
	_, err := newThread(r, r.Call())
	provisionrig.RequireKind(t, err, problem.KindNeedsApproval)
	assertion.RequireEqual(t, len(r.Host.Operations.Started()), 0)
	assertion.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}
