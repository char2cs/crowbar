package retry_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

type refusalCase struct {
	name     string
	retryOf  func(f RetryFixture) string
	State    func(f RetryFixture) string
	wantKind problem.ErrorKind
}

func (tc refusalCase) run(t *testing.T) {
	f := FailedFolder(t, fake.NewRepo(t), t.TempDir())
	call := f.Call(tc.State(f))
	call.RetryOf = tc.retryOf(f)
	_, err := f.R.Service.Retry(call, "")
	RequireKind(t, err, tc.wantKind)
	RequireEqual(t, len(f.R.Host.Operations.Started()), 0)
}

func TestRetryRefusals(t *testing.T) {
	ownKey := func(f RetryFixture) string { return f.Key }
	noState := func(RetryFixture) string { return "" }
	cases := []refusalCase{
		{
			name:     "no folder to repair",
			retryOf:  func(RetryFixture) string { return "" },
			State:    noState,
			wantKind: problem.KindInvalid,
		},
		{
			name: "unknown folder",
			retryOf: func(RetryFixture) string {
				return RepoPrefix + "/nowhere" + WorktreeMark + "/x"
			},
			State:    noState,
			wantKind: problem.KindNotFound,
		},
		{
			name:     "state of another owner",
			retryOf:  ownKey,
			State:    func(RetryFixture) string { return `{"kind":"integrate","folders":["a"]}` },
			wantKind: problem.KindInvalid,
		},
		{
			name:     "state without a kind",
			retryOf:  ownKey,
			State:    func(RetryFixture) string { return `{"branch":"feat/x","sha":"abc"}` },
			wantKind: problem.KindInvalid,
		},
		{
			name:     "malformed state",
			retryOf:  ownKey,
			State:    func(RetryFixture) string { return "{" },
			wantKind: problem.KindInvalid,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRetryPlaceholderAddsTheExistingBranch(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "feature")
	key := RepoPrefix + r.Repo.Dir() + BranchMark + "feature"
	parent := r.RepoKey()
	r.Seed(spec.Spec{
		Key:    key,
		Parent: &parent,
		State:  spec.State{Phase: spec.PhaseFailed, Detail: "held"},
	})
	call := r.Call()
	call.PendingThreadID = ""
	call.RetryOf = key
	if _, err := r.Service.Retry(call, ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
	folder := r.Folder(key)
	RequireEqual(t, folder.Spec.State.Phase, "ready")
	RequireEqual(t, r.Repo.Git("-C", *folder.Spec.Path, "symbolic-ref", "--short", "HEAD"), "feature")
	if !slices.Equal(r.Worktrees.Calls, []string{"add-existing feature"}) {
		t.Fatalf("calls = %v", r.Worktrees.Calls)
	}
}

func TestRetryOfARepoRowIsInvalid(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Seed(spec.Spec{Key: r.RepoKey(), State: spec.State{Phase: spec.PhaseFailed}})
	call := r.Call()
	call.RetryOf = r.RepoKey()
	_, err := r.Service.Retry(call, "")
	RequireKind(t, err, problem.KindInvalid)
}

type savedlessCase struct {
	name   string
	holder checkout.Holder
	reason string
}

func (tc savedlessCase) run(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "feature")
	r.Worktrees.Holder = tc.holder
	key := RepoPrefix + r.Repo.Dir() + WorktreeMark + "/gone"
	r.Seed(spec.Spec{Key: key, Style: style.Style{Label: "feature"}, State: spec.State{Phase: spec.PhaseFailed, Detail: "boom"}})
	call := r.Call()
	call.PendingThreadID = ""
	call.SpaceRoot = "/work"
	call.RetryOf = key
	_, err := r.Service.Retry(call, "")
	if tc.reason != "" {
		RequireKind(t, err, problem.KindFailed)
		RequireEqual(t, problem.AsError(err).Message, tc.reason)
		RequireEqual(t, len(r.Worktrees.Calls), 0)
		return
	}
	if err != nil || !slices.Equal(r.Worktrees.Calls, []string{"add-existing feature"}) {
		t.Fatalf("err = %v, calls = %v", err, r.Worktrees.Calls)
	}
}

func TestRetryWithoutSavedStateAddsTheBranchOfTheRow(t *testing.T) {
	cases := []savedlessCase{
		{name: "branch from the label"},
		{name: "held inside the Space", holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/app"}, reason: "branch feature is checked out at /work/app"},
		{name: "held outside the Space", holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/elsewhere"}, reason: "held outside this Space"},
		{name: "held by Crowbar", holder: checkout.Holder{Kind: checkout.HeldByManaged, Path: "/crowbar/wt"}, reason: "branch is checked out in another Crowbar workspace"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRetryWithoutSavedStateNeedsABranch(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	key := RepoPrefix + r.Repo.Dir() + WorktreeMark + "/gone"
	r.Seed(spec.Spec{Key: key, State: spec.State{Phase: spec.PhaseFailed}})
	call := r.Call()
	call.RetryOf = key
	_, err := r.Service.Retry(call, "")
	RequireKind(t, err, problem.KindInvalid)
}
