package craft_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

type convergeCase struct {
	name      string
	prepare   func(f provisionrig.RetryFixture)
	wantCalls []string
	wantErr   string
}

func (tc convergeCase) run(t *testing.T) {
	f := provisionrig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	tc.prepare(f)
	result, err := f.R.Service.Retry(f.Call(f.State()), "")
	folder := f.R.Folder(f.Key)
	if tc.wantErr != "" {
		provisionrig.RequireKind(t, err, problem.KindFailed)
		assertion.RequireEqual(t, folder.Spec.State.Phase, "failed")
		assertion.RequireEqual(t, folder.Spec.State.Detail, tc.wantErr)
		return
	}
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, result), f.Key)
	assertion.RequireEqual(t, folder.Spec.State.Phase, "ready")
	assertion.RequireEqual(t, *folder.Spec.Path, f.Path)
	assertion.RequireEqual(t, *folder.Spec.ForThread, provisionrig.ThreadID)
	assertion.RequireEqual(t, f.R.Repo.Git("-C", f.Path, "symbolic-ref", "--short", "HEAD"), provisionrig.FeatBranch)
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
			prepare: func(f provisionrig.RetryFixture) {
				f.R.Repo.Git("worktree", "add", "-b", provisionrig.FeatBranch, f.Path)
			},
		},
		{
			name:      "the branch still at the recorded sha is added without -b",
			prepare:   func(f provisionrig.RetryFixture) { f.R.Repo.Git("branch", provisionrig.FeatBranch) },
			wantCalls: []string{"add-existing feat/x"},
		},
		{
			name: "the branch for another reason fails",
			prepare: func(f provisionrig.RetryFixture) {
				f.R.Repo.Git("checkout", "--quiet", "-b", provisionrig.FeatBranch)
				f.R.Repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
				f.R.Repo.Git("checkout", "--quiet", provisionrig.MainBranch)
			},
			wantErr: "branch feat/x already exists",
		},
		{
			name:      "no branch yet adds it from the recorded sha",
			prepare:   func(provisionrig.RetryFixture) {},
			wantCalls: []string{"add-branch feat/x %s"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadReplayAdoptsTheWorktreeItMade(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	first, err := newThread(r, r.Call(), provisionrig.NewBranchValues)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := newThread(r, r.Call(), provisionrig.NewBranchValues)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, second), provisionrig.FolderOf(t, first))
	assertion.RequireEqual(t, r.AddCalls(), 1)
	assertion.RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	folder := r.Folder(provisionrig.FolderOf(t, second))
	assertion.RequireEqual(t, *folder.Spec.ForThread, provisionrig.ThreadID)
	assertion.RequireEqual(t, folder.Spec.State.Phase, "ready")
}

func TestNewThreadReplayWithoutANameReusesTheWorktree(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	first, err := newThread(r, call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := newThread(r, call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, second), provisionrig.FolderOf(t, first))
	assertion.RequireEqual(t, r.AddCalls(), 1)
	assertion.RequireEqual(t, len(r.Host.Folders.Allocations()), 1)
	assertion.RequireEqual(t, len(strings.Fields(r.Repo.Git("branch", "--format=%(refname:short)"))), 2)
}
