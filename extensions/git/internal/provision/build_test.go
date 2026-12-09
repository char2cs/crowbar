package provision_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type convergeCase struct {
	name      string
	prepare   func(f retryFixture)
	wantCalls []string
	wantErr   string
}

func (tc convergeCase) run(t *testing.T) {
	f := failedFolder(t)
	tc.prepare(f)
	result, err := f.r.service.Retry(f.call(f.state()), "")
	folder := f.r.folder(f.key)
	if tc.wantErr != "" {
		requireKind(t, err, guest.KindFailed)
		requireEqual(t, folder.Spec.State.Phase, "failed")
		requireEqual(t, folder.Spec.State.Detail, tc.wantErr)
		return
	}
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	requireEqual(t, folderOf(t, result), f.key)
	requireEqual(t, folder.Spec.State.Phase, "ready")
	requireEqual(t, *folder.Spec.Path, f.path)
	requireEqual(t, *folder.Spec.ForThread, threadID)
	requireEqual(t, f.r.repo.Git("-C", f.path, "symbolic-ref", "--short", "HEAD"), featBranch)
	want := make([]string, 0, len(tc.wantCalls))
	for _, call := range tc.wantCalls {
		want = append(want, strings.ReplaceAll(call, "%s", f.sha))
	}
	if !slices.Equal(f.r.worktrees.calls, want) {
		t.Fatalf("calls = %v, want %v", f.r.worktrees.calls, want)
	}
}

func TestRetryConvergence(t *testing.T) {
	cases := []convergeCase{
		{
			name: "a valid worktree on the branch is adopted",
			prepare: func(f retryFixture) {
				f.r.repo.Git("worktree", "add", "-b", featBranch, f.path)
			},
		},
		{
			name:      "the branch still at the recorded sha is added without -b",
			prepare:   func(f retryFixture) { f.r.repo.Git("branch", featBranch) },
			wantCalls: []string{"add-existing feat/x"},
		},
		{
			name: "the branch for another reason fails",
			prepare: func(f retryFixture) {
				f.r.repo.Git("checkout", "--quiet", "-b", featBranch)
				f.r.repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
				f.r.repo.Git("checkout", "--quiet", mainBranch)
			},
			wantErr: "branch feat/x already exists",
		},
		{
			name:      "no branch yet adds it from the recorded sha",
			prepare:   func(retryFixture) {},
			wantCalls: []string{"add-branch feat/x %s"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadReplayAdoptsTheWorktreeItMade(t *testing.T) {
	r := newRig(t)
	first, err := r.service.NewThread(r.call(), newBranchValues)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.service.NewThread(r.call(), newBranchValues)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	requireEqual(t, folderOf(t, second), folderOf(t, first))
	requireEqual(t, r.addCalls(), 1)
	requireEqual(t, len(r.host.Folders.Allocations()), 1)
	folder := r.folder(folderOf(t, second))
	requireEqual(t, *folder.Spec.ForThread, threadID)
	requireEqual(t, folder.Spec.State.Phase, "ready")
}

func TestNewThreadReplayWithoutANameReusesTheWorktree(t *testing.T) {
	r := newRig(t)
	call := r.call()
	first, err := r.service.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := r.service.NewThread(call, `{"where":"new-branch"}`)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	requireEqual(t, folderOf(t, second), folderOf(t, first))
	requireEqual(t, r.addCalls(), 1)
	requireEqual(t, len(r.host.Folders.Allocations()), 1)
	requireEqual(t, len(strings.Fields(r.repo.Git("branch", "--format=%(refname:short)"))), 2)
}
