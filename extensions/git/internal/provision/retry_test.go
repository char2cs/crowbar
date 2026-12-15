package provision_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type retryFixture struct {
	r    *rig
	key  string
	path string
	sha  string
}

func failedFolder(t *testing.T) (f retryFixture) {
	t.Helper()
	r := newRig(t)
	path := r.path("feat-x.1")
	key := testKeys{}.Worktree(r.repo.Dir(), path)
	parent := r.repoKey()
	thread := threadID
	r.seed(provision.Spec{
		Key:       key,
		Parent:    &parent,
		Path:      &path,
		Style:     provision.Style{Font: provision.FontText, Label: featBranch, TitleFrom: provision.TitleFromThread},
		State:     provision.State{Phase: provision.PhaseFailed, Detail: "Crowbar restarted"},
		ForThread: &thread,
	})
	r.folders.pinned["feat-x"] = path
	return retryFixture{r: r, key: key, path: path, sha: r.head()}
}

func (f retryFixture) call(state string) guest.Call {
	call := f.r.call()
	call.PendingThreadID = ""
	call.RetryOf = f.key
	call.RetryState = state
	return call
}

func (f retryFixture) state() string {
	return fmt.Sprintf(`{"kind":"provision","branch":%q,"sha":%q}`, featBranch, f.sha)
}

type refusalCase struct {
	name     string
	retryOf  func(f retryFixture) string
	state    func(f retryFixture) string
	wantKind guest.ErrorKind
}

func (tc refusalCase) run(t *testing.T) {
	f := failedFolder(t)
	call := f.call(tc.state(f))
	call.RetryOf = tc.retryOf(f)
	_, err := f.r.service.Retry(call, "")
	requireKind(t, err, tc.wantKind)
	requireEqual(t, len(f.r.host.Operations.Started()), 0)
}

func TestRetryRefusals(t *testing.T) {
	ownKey := func(f retryFixture) string { return f.key }
	noState := func(retryFixture) string { return "" }
	cases := []refusalCase{
		{
			name:     "no folder to repair",
			retryOf:  func(retryFixture) string { return "" },
			state:    noState,
			wantKind: guest.KindInvalid,
		},
		{
			name:     "unknown folder",
			retryOf:  func(retryFixture) string { return repoPrefix + "/nowhere" + worktreeMark + "/x" },
			state:    noState,
			wantKind: guest.KindNotFound,
		},
		{name: "no recorded branch", retryOf: ownKey, state: noState, wantKind: guest.KindInvalid},
		{
			name:     "state of another owner",
			retryOf:  ownKey,
			state:    func(retryFixture) string { return `{"kind":"integrate","folders":["a"]}` },
			wantKind: guest.KindInvalid,
		},
		{
			name:     "state without a kind",
			retryOf:  ownKey,
			state:    func(retryFixture) string { return `{"branch":"feat/x","sha":"abc"}` },
			wantKind: guest.KindInvalid,
		},
		{
			name:     "malformed state",
			retryOf:  ownKey,
			state:    func(retryFixture) string { return "{" },
			wantKind: guest.KindInvalid,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRetryPlaceholderAddsTheExistingBranch(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "feature")
	key := repoPrefix + r.repo.Dir() + branchMark + "feature"
	parent := r.repoKey()
	r.seed(provision.Spec{
		Key:    key,
		Parent: &parent,
		State:  provision.State{Phase: provision.PhaseFailed, Detail: "held"},
	})
	call := r.call()
	call.PendingThreadID = ""
	call.RetryOf = key
	if _, err := r.service.Retry(call, ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
	folder := r.folder(key)
	requireEqual(t, folder.Spec.State.Phase, "ready")
	requireEqual(t, r.repo.Git("-C", *folder.Spec.Path, "symbolic-ref", "--short", "HEAD"), "feature")
	if !slices.Equal(r.worktrees.calls, []string{"add-existing feature"}) {
		t.Fatalf("calls = %v", r.worktrees.calls)
	}
}

func TestRetryOfARepoRowIsInvalid(t *testing.T) {
	r := newRig(t)
	r.seed(provision.Spec{Key: r.repoKey(), State: provision.State{Phase: provision.PhaseFailed}})
	call := r.call()
	call.RetryOf = r.repoKey()
	_, err := r.service.Retry(call, "")
	requireKind(t, err, guest.KindInvalid)
}
