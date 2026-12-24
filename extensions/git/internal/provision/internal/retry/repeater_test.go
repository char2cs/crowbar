package retry_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/provisiongit"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

type refusalCase struct {
	name     string
	retryOf  func(f provisionrig.RetryFixture) string
	State    func(f provisionrig.RetryFixture) string
	wantKind problem.ErrorKind
}

func (tc refusalCase) run(t *testing.T) {
	f := provisionrig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	call := f.Call(tc.State(f))
	call.RetryOf = tc.retryOf(f)
	_, err := f.R.Service.Retry(call, "")
	provisionrig.RequireKind(t, err, tc.wantKind)
	assertion.RequireEqual(t, len(f.R.Host.Operations.Started()), 0)
}

func TestRetryRefusals(t *testing.T) {
	ownKey := func(f provisionrig.RetryFixture) string { return f.Key }
	noState := func(provisionrig.RetryFixture) string { return "" }
	cases := []refusalCase{
		{
			name:     "no folder to repair",
			retryOf:  func(provisionrig.RetryFixture) string { return "" },
			State:    noState,
			wantKind: problem.KindInvalid,
		},
		{
			name: "unknown folder",
			retryOf: func(provisionrig.RetryFixture) string {
				return provisiongit.RepoPrefix + "/nowhere" + provisiongit.WorktreeMark + "/x"
			},
			State:    noState,
			wantKind: problem.KindNotFound,
		},
		{
			name:     "state of another owner",
			retryOf:  ownKey,
			State:    func(provisionrig.RetryFixture) string { return `{"kind":"integrate","folders":["a"]}` },
			wantKind: problem.KindInvalid,
		},
		{
			name:     "state without a kind",
			retryOf:  ownKey,
			State:    func(provisionrig.RetryFixture) string { return `{"branch":"feat/x","sha":"abc"}` },
			wantKind: problem.KindInvalid,
		},
		{
			name:     "malformed state",
			retryOf:  ownKey,
			State:    func(provisionrig.RetryFixture) string { return "{" },
			wantKind: problem.KindInvalid,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRetryPlaceholderAddsTheExistingBranch(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "feature")
	key := provisiongit.RepoPrefix + r.Repo.Dir() + provisiongit.BranchMark + "feature"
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
	assertion.RequireEqual(t, folder.Spec.State.Phase, "ready")
	assertion.RequireEqual(t, r.Repo.Git("-C", *folder.Spec.Path, "symbolic-ref", "--short", "HEAD"), "feature")
	if !slices.Equal(r.Worktrees.Calls, []string{"add-existing feature"}) {
		t.Fatalf("calls = %v", r.Worktrees.Calls)
	}
}

func TestRetryOfABranchRowThatGotItsOwnFolderAddsTheBranchItIsOn(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "renamed")
	key := provisiongit.RepoPrefix + r.Repo.Dir() + provisiongit.BranchMark + "feature"
	path := r.Path("own")
	r.Seed(spec.Spec{Key: key, Path: &path, Style: style.Style{Label: "renamed"}, State: spec.State{Phase: spec.PhaseFailed, Detail: "boom"}})
	call := r.Call()
	call.PendingThreadID = ""
	call.RetryOf = key
	if _, err := r.Service.Retry(call, ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if !slices.Equal(r.Worktrees.Calls, []string{"add-existing renamed"}) {
		t.Fatalf("calls = %v", r.Worktrees.Calls)
	}
}

func TestRetryOfARepoRowIsInvalid(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Seed(spec.Spec{Key: r.RepoKey(), State: spec.State{Phase: spec.PhaseFailed}})
	call := r.Call()
	call.RetryOf = r.RepoKey()
	_, err := r.Service.Retry(call, "")
	provisionrig.RequireKind(t, err, problem.KindInvalid)
}

type savedlessCase struct {
	name   string
	holder checkout.Holder
	reason string
}

func (tc savedlessCase) run(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "feature")
	r.Worktrees.Holder = tc.holder
	key := provisiongit.RepoPrefix + r.Repo.Dir() + provisiongit.WorktreeMark + "/gone"
	r.Seed(spec.Spec{Key: key, Style: style.Style{Label: "feature"}, State: spec.State{Phase: spec.PhaseFailed, Detail: "boom"}})
	call := r.Call()
	call.PendingThreadID = ""
	call.SpaceRoot = "/work"
	call.RetryOf = key
	_, err := r.Service.Retry(call, "")
	if tc.reason != "" {
		provisionrig.RequireKind(t, err, problem.KindFailed)
		assertion.RequireEqual(t, problem.AsError(err).Message, tc.reason)
		assertion.RequireEqual(t, len(r.Worktrees.Calls), 0)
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
		{name: "held outside the Space", holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/elsewhere"}, reason: "held outside this Space, at /elsewhere"},
		{name: "held by Crowbar", holder: checkout.Holder{Kind: checkout.HeldByManaged, Path: "/crowbar/wt"}, reason: "branch is checked out in another Crowbar workspace"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRetryWithoutSavedStateNeedsABranch(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	key := provisiongit.RepoPrefix + r.Repo.Dir() + provisiongit.WorktreeMark + "/gone"
	r.Seed(spec.Spec{Key: key, State: spec.State{Phase: spec.PhaseFailed}})
	call := r.Call()
	call.RetryOf = key
	_, err := r.Service.Retry(call, "")
	provisionrig.RequireKind(t, err, problem.KindInvalid)
}

type ownWorktreeCase struct {
	name  string
	state func(f provisionrig.RetryFixture) string
	kind  checkout.HolderKind
}

func (tc ownWorktreeCase) run(t *testing.T) {
	f := provisionrig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	f.R.Repo.Git("worktree", "add", "--quiet", "-b", provisionrig.FeatBranch, f.Path)
	f.R.Folders.Pinned["feat-x"] = f.R.Path("elsewhere")
	f.R.Worktrees.Holder = checkout.Holder{Kind: tc.kind, Path: f.Path + "/"}
	call := f.Call(tc.state(f))
	call.SpaceRoot = "/work"
	if _, err := f.R.Service.Retry(call, ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
	folder := f.R.Folder(f.Key)
	assertion.RequireEqual(t, folder.Spec.State.Phase, "ready")
	assertion.RequireEqual(t, *folder.Spec.Path, f.Path)
	assertion.RequireEqual(t, len(f.R.Worktrees.Calls), 0)
}

func TestRetryAdoptsTheWorktreeAtTheRowsOwnPath(t *testing.T) {
	saved := func(f provisionrig.RetryFixture) string { return f.State() }
	savedless := func(provisionrig.RetryFixture) string { return "" }
	cases := []ownWorktreeCase{
		{name: "with saved state", state: saved, kind: checkout.HeldByManaged},
		{name: "without saved state", state: savedless, kind: checkout.HeldByManaged},
		{name: "not yet counted as Crowbar's", state: savedless, kind: checkout.HeldByExternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
