package retry_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

type refusalCase struct {
	name     string
	retryOf  func(f rig.RetryFixture) string
	State    func(f rig.RetryFixture) string
	wantKind problem.ErrorKind
}

func (tc refusalCase) run(t *testing.T) {
	f := rig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	call := f.Call(tc.State(f))
	call.RetryOf = tc.retryOf(f)
	_, err := f.R.Service.Retry(call, "")
	rig.RequireKind(t, err, tc.wantKind)
	rig.RequireEqual(t, len(f.R.Host.Operations.Started()), 0)
}

func TestRetryRefusals(t *testing.T) {
	ownKey := func(f rig.RetryFixture) string { return f.Key }
	noState := func(rig.RetryFixture) string { return "" }
	cases := []refusalCase{
		{
			name:     "no folder to repair",
			retryOf:  func(rig.RetryFixture) string { return "" },
			State:    noState,
			wantKind: problem.KindInvalid,
		},
		{
			name: "unknown folder",
			retryOf: func(rig.RetryFixture) string {
				return vcs.RepoPrefix + "/nowhere" + vcs.WorktreeMark + "/x"
			},
			State:    noState,
			wantKind: problem.KindNotFound,
		},
		{name: "no recorded branch", retryOf: ownKey, State: noState, wantKind: problem.KindInvalid},
		{
			name:     "state of another owner",
			retryOf:  ownKey,
			State:    func(rig.RetryFixture) string { return `{"kind":"integrate","folders":["a"]}` },
			wantKind: problem.KindInvalid,
		},
		{
			name:     "state without a kind",
			retryOf:  ownKey,
			State:    func(rig.RetryFixture) string { return `{"branch":"feat/x","sha":"abc"}` },
			wantKind: problem.KindInvalid,
		},
		{
			name:     "malformed state",
			retryOf:  ownKey,
			State:    func(rig.RetryFixture) string { return "{" },
			wantKind: problem.KindInvalid,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRetryPlaceholderAddsTheExistingBranch(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "feature")
	key := vcs.RepoPrefix + r.Repo.Dir() + vcs.BranchMark + "feature"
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
	rig.RequireEqual(t, folder.Spec.State.Phase, "ready")
	rig.RequireEqual(t, r.Repo.Git("-C", *folder.Spec.Path, "symbolic-ref", "--short", "HEAD"), "feature")
	if !slices.Equal(r.Worktrees.Calls, []string{"add-existing feature"}) {
		t.Fatalf("calls = %v", r.Worktrees.Calls)
	}
}

func TestRetryOfARepoRowIsInvalid(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Seed(spec.Spec{Key: r.RepoKey(), State: spec.State{Phase: spec.PhaseFailed}})
	call := r.Call()
	call.RetryOf = r.RepoKey()
	_, err := r.Service.Retry(call, "")
	rig.RequireKind(t, err, problem.KindInvalid)
}
