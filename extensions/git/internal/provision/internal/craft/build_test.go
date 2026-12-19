package craft_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

type convergeCase struct {
	name      string
	prepare   func(f rig.RetryFixture)
	wantCalls []string
	wantErr   string
}

func (tc convergeCase) run(t *testing.T) {
	f := rig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	tc.prepare(f)
	result, err := f.R.Service.Retry(f.Call(f.State()), "")
	folder := f.R.Folder(f.Key)
	if tc.wantErr != "" {
		rig.RequireKind(t, err, problem.KindFailed)
		rig.RequireEqual(t, folder.Spec.State.Phase, "failed")
		rig.RequireEqual(t, folder.Spec.State.Detail, tc.wantErr)
		return
	}
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	rig.RequireEqual(t, rig.FolderOf(t, result), f.Key)
	rig.RequireEqual(t, folder.Spec.State.Phase, "ready")
	rig.RequireEqual(t, *folder.Spec.Path, f.Path)
	rig.RequireEqual(t, *folder.Spec.ForThread, rig.ThreadID)
	rig.RequireEqual(t, f.R.Repo.Git("-C", f.Path, "symbolic-ref", "--short", "HEAD"), rig.FeatBranch)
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
			prepare: func(f rig.RetryFixture) {
				f.R.Repo.Git("worktree", "add", "-b", rig.FeatBranch, f.Path)
			},
		},
		{
			name:      "the branch still at the recorded sha is added without -b",
			prepare:   func(f rig.RetryFixture) { f.R.Repo.Git("branch", rig.FeatBranch) },
			wantCalls: []string{"add-existing feat/x"},
		},
		{
			name: "the branch for another reason fails",
			prepare: func(f rig.RetryFixture) {
				f.R.Repo.Git("checkout", "--quiet", "-b", rig.FeatBranch)
				f.R.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
				f.R.Repo.Git("checkout", "--quiet", rig.MainBranch)
			},
			wantErr: "branch feat/x already exists",
		},
		{
			name:      "no branch yet adds it from the recorded sha",
			prepare:   func(rig.RetryFixture) {},
			wantCalls: []string{"add-branch feat/x %s"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadReplayAdoptsTheWorktreeItMade(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	first, err := r.Service.NewThread(r.Call(), rig.NewBranchValues)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.Service.NewThread(r.Call(), rig.NewBranchValues)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	rig.RequireEqual(t, rig.FolderOf(t, second), rig.FolderOf(t, first))
	rig.RequireEqual(t, r.AddCalls(), 1)
	rig.RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	folder := r.Folder(rig.FolderOf(t, second))
	rig.RequireEqual(t, *folder.Spec.ForThread, rig.ThreadID)
	rig.RequireEqual(t, folder.Spec.State.Phase, "ready")
}

func TestNewThreadReplayWithoutANameReusesTheWorktree(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	first, err := r.Service.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.Service.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	rig.RequireEqual(t, rig.FolderOf(t, second), rig.FolderOf(t, first))
	rig.RequireEqual(t, r.AddCalls(), 1)
	rig.RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	rig.RequireEqual(t, len(strings.Fields(r.Repo.Git("branch", "--format=%(refname:short)"))), 2)
}
