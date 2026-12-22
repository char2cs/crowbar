package craft_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type convergeCase struct {
	name      string
	prepare   func(f RetryFixture)
	wantCalls []string
	wantErr   string
}

func (tc convergeCase) run(t *testing.T) {
	f := FailedFolder(t, fake.NewRepo(t), t.TempDir())
	tc.prepare(f)
	result, err := f.R.Service.Retry(f.Call(f.State()), "")
	folder := f.R.Folder(f.Key)
	if tc.wantErr != "" {
		RequireKind(t, err, problem.KindFailed)
		RequireEqual(t, folder.Spec.State.Phase, "failed")
		RequireEqual(t, folder.Spec.State.Detail, tc.wantErr)
		return
	}
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	RequireEqual(t, FolderOf(t, result), f.Key)
	RequireEqual(t, folder.Spec.State.Phase, "ready")
	RequireEqual(t, *folder.Spec.Path, f.Path)
	RequireEqual(t, *folder.Spec.ForThread, ThreadID)
	RequireEqual(t, f.R.Repo.Git("-C", f.Path, "symbolic-ref", "--short", "HEAD"), FeatBranch)
	want := make([]string, 0, len(tc.wantCalls))
	for _, call := range tc.wantCalls {
		want = append(want, strings.ReplaceAll(call, "%s", f.Sha))
	}
	if !slices.Equal(f.R.Worktrees.Calls, want) {
		t.Fatalf("calls = %v, want %v", f.R.Worktrees.Calls, want)
	}
}

func TestRetryConvergence(t *testing.T) {
	cases := []convergeCase{
		{
			name: "a valid worktree on the branch is adopted",
			prepare: func(f RetryFixture) {
				f.R.Repo.Git("worktree", "add", "-b", FeatBranch, f.Path)
			},
		},
		{
			name:      "the branch still at the recorded sha is added without -b",
			prepare:   func(f RetryFixture) { f.R.Repo.Git("branch", FeatBranch) },
			wantCalls: []string{"add-existing feat/x"},
		},
		{
			name: "the branch for another reason fails",
			prepare: func(f RetryFixture) {
				f.R.Repo.Git("checkout", "--quiet", "-b", FeatBranch)
				f.R.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
				f.R.Repo.Git("checkout", "--quiet", MainBranch)
			},
			wantErr: "branch feat/x already exists",
		},
		{
			name:      "no branch yet adds it from the recorded sha",
			prepare:   func(RetryFixture) {},
			wantCalls: []string{"add-branch feat/x %s"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadReplayAdoptsTheWorktreeItMade(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	first, err := r.NewThread(r.Call(), NewBranchValues)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.NewThread(r.Call(), NewBranchValues)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	RequireEqual(t, FolderOf(t, second), FolderOf(t, first))
	RequireEqual(t, r.AddCalls(), 1)
	RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	folder := r.Folder(FolderOf(t, second))
	RequireEqual(t, *folder.Spec.ForThread, ThreadID)
	RequireEqual(t, folder.Spec.State.Phase, "ready")
}

func TestNewThreadReplayWithoutANameReusesTheWorktree(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	first, err := r.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	RequireEqual(t, FolderOf(t, second), FolderOf(t, first))
	RequireEqual(t, r.AddCalls(), 1)
	RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	RequireEqual(t, len(strings.Fields(r.Repo.Git("branch", "--format=%(refname:short)"))), 2)
}
