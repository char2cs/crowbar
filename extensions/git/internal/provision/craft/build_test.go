package craft_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/retryfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/spawnfix"
)

type convergeCase struct {
	name      string
	prepare   func(f retryfix.RetryFixture)
	wantCalls []string
	wantErr   string
}

func (tc convergeCase) run(t *testing.T) {
	f := retryfix.FailedFolder(t)
	tc.prepare(f)
	result, err := f.R.Service.Retry(f.Call(f.State()), "")
	folder := f.R.Folder(f.Key)
	if tc.wantErr != "" {
		rootfix.RequireKind(t, err, problem.KindFailed)
		rootfix.RequireEqual(t, folder.Spec.State.Phase, "failed")
		rootfix.RequireEqual(t, folder.Spec.State.Detail, tc.wantErr)
		return
	}
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	rootfix.RequireEqual(t, rootfix.FolderOf(t, result), f.Key)
	rootfix.RequireEqual(t, folder.Spec.State.Phase, "ready")
	rootfix.RequireEqual(t, *folder.Spec.Path, f.Path)
	rootfix.RequireEqual(t, *folder.Spec.ForThread, rootfix.ThreadID)
	rootfix.RequireEqual(t, f.R.Repo.Git("-C", f.Path, "symbolic-ref", "--short", "HEAD"), spawnfix.FeatBranch)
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
			prepare: func(f retryfix.RetryFixture) {
				f.R.Repo.Git("worktree", "add", "-b", spawnfix.FeatBranch, f.Path)
			},
		},
		{
			name:      "the branch still at the recorded sha is added without -b",
			prepare:   func(f retryfix.RetryFixture) { f.R.Repo.Git("branch", spawnfix.FeatBranch) },
			wantCalls: []string{"add-existing feat/x"},
		},
		{
			name: "the branch for another reason fails",
			prepare: func(f retryfix.RetryFixture) {
				f.R.Repo.Git("checkout", "--quiet", "-b", spawnfix.FeatBranch)
				f.R.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
				f.R.Repo.Git("checkout", "--quiet", rootfix.MainBranch)
			},
			wantErr: "branch feat/x already exists",
		},
		{
			name:      "no branch yet adds it from the recorded sha",
			prepare:   func(retryfix.RetryFixture) {},
			wantCalls: []string{"add-branch feat/x %s"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadReplayAdoptsTheWorktreeItMade(t *testing.T) {
	r := rootfix.NewRig(t)
	first, err := r.Service.NewThread(r.Call(), spawnfix.NewBranchValues)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.Service.NewThread(r.Call(), spawnfix.NewBranchValues)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	rootfix.RequireEqual(t, rootfix.FolderOf(t, second), rootfix.FolderOf(t, first))
	rootfix.RequireEqual(t, r.AddCalls(), 1)
	rootfix.RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	folder := r.Folder(rootfix.FolderOf(t, second))
	rootfix.RequireEqual(t, *folder.Spec.ForThread, rootfix.ThreadID)
	rootfix.RequireEqual(t, folder.Spec.State.Phase, "ready")
}

func TestNewThreadReplayWithoutANameReusesTheWorktree(t *testing.T) {
	r := rootfix.NewRig(t)
	call := r.Call()
	first, err := r.Service.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.Service.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	rootfix.RequireEqual(t, rootfix.FolderOf(t, second), rootfix.FolderOf(t, first))
	rootfix.RequireEqual(t, r.AddCalls(), 1)
	rootfix.RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	rootfix.RequireEqual(t, len(strings.Fields(r.Repo.Git("branch", "--format=%(refname:short)"))), 2)
}
