package branchout_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	spaceID       = "space-1"
	threadID      = "thread-1"
	turnID        = "turn-1"
	gitTemplate   = "git"
	mainBranch    = "main"
	repoPrefix    = "repo:"
	worktreeMark  = "/wt:"
	branchMark    = "/branch:"
	noticeSurface = "thread.notices"
	cutAction     = "git.branch-out-cut"
	retryAction   = "git.branch-out-retry"
	oldBranch     = "old-name"
	cutBranch     = "feat"
	cutValues     = `{"branch":"feat"}`
)

type rig struct {
	t         *testing.T
	repo      *fake.Repo
	host      *fake.Host
	threads   *hostThreads
	git       *execGit
	worktrees *gitWorktrees
	names     *sequenceNames
	locks     lockSet
	chips     *recordingChips
	log       *recorder
	service   *branchout.Service
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := &execGit{exec: repo.Process()}
	turn := turn.TurnInfo{ID: turnID}
	host.Threads.Seed(thread.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn}, "")
	r = &rig{
		t:         t,
		repo:      repo,
		host:      host,
		threads:   &hostThreads{host: host, pending: map[string]string{}, failed: map[string]string{}},
		git:       git,
		worktrees: &gitWorktrees{git: git},
		names:     &sequenceNames{queue: []string{"aaaa1111", "bbbb2222"}},
		locks:     lockSet{locked: map[string]bool{}},
		chips:     &recordingChips{},
		log:       &recorder{},
	}
	r.service = branchout.New(branchout.Deps{
		Threads:    r.threads,
		Notices:    hostNotices{host: host},
		Folders:    hostFolders{host: host},
		Allocator:  hostFolders{host: host},
		Keys:       testKeys{},
		Git:        git,
		Worktrees:  r.worktrees,
		Operations: hostOperations{host: host},
		Names:      r.names,
		Locks:      r.locks,
		Chips:      r.chips,
		Logger:     r.log,
	})
	return r
}

func (r *rig) repoKey() string {
	return repoPrefix + r.repo.Dir()
}

func (r *rig) call() invocation.Call {
	return invocation.Call{
		SpaceID:   spaceID,
		FolderKey: r.repoKey(),
		ThreadID:  threadID,
		CWD:       r.repo.Dir(),
	}
}

func (r *rig) callAt(key string) invocation.Call {
	call := r.call()
	call.FolderKey = key
	return call
}

func (r *rig) queue() (
	key string,
	path string,
) {
	r.t.Helper()
	path = r.path("feat")
	key = repoPrefix + r.repo.Dir() + worktreeMark + path
	r.threads.pending[threadID] = key
	return key, path
}

func (r *rig) worktree() (
	key string,
	path string,
) {
	r.t.Helper()
	path = r.path("old")
	r.repo.Git("worktree", "add", path, "-b", oldBranch)
	key = repoPrefix + r.repo.Dir() + worktreeMark + path
	spec := fakefolder.FolderSpec{
		SpaceID: spaceID,
		Key:     key,
		Path:    &path,
		Style:   fakefolder.Style{Font: "text", Label: oldBranch, TitleFrom: "thread"},
		State:   fakefolder.FolderState{Phase: fakefolder.PhaseReady},
	}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
	return key, path
}

func (r *rig) drawThreadAsFolder() {
	r.t.Helper()
	thread := threadID
	spec := fakefolder.FolderSpec{SpaceID: spaceID, Key: r.repoKey(), ForThread: &thread}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
}

func (r *rig) fail(call fault.CallName) {
	r.host.Faults.Inject(call, fault.NewError(fault.KindFailed, "boom"), 1)
}

func (r *rig) operation() (
	started *operation.Operation,
	outcome operation.Outcome,
) {
	r.t.Helper()
	operations := r.host.Operations.Started()
	if len(operations) != 1 {
		r.t.Fatalf("operations = %d, want one", len(operations))
	}
	outcome, finished := operations[0].Result()
	requireEqual(r.t, finished, true)
	return operations[0], outcome
}

func (r *rig) requireQueued(branch string) {
	r.t.Helper()
	moves := r.host.Threads.Moves()
	allocations := r.host.Folders.Allocations()
	if len(moves) != 1 || len(allocations) != 1 {
		r.t.Fatalf("moves = %+v, allocations = %+v, want one each", moves, allocations)
	}
	requireEqual(r.t, allocations[0].Hint, strings.ReplaceAll(branch, "/", "-"))
	requireEqual(r.t, moves[0].Folder, r.repoKey()+worktreeMark+allocations[0].Path)
	requireEqual(r.t, *moves[0].Prepare, cutAction)
	requireEqual(r.t, *moves[0].PrepareValues, `{"branch":"`+branch+`"}`)
}

func (r *rig) requireNothingQueued() {
	r.t.Helper()
	requireEqual(r.t, len(r.host.Threads.Moves()), 0)
	requireEqual(r.t, len(r.host.Folders.Allocations()), 0)
}

func (r *rig) notice() view.Notice {
	r.t.Helper()
	items := r.host.Decorations.Get(noticeTarget(threadID), noticeSurface)
	if len(items) != 1 || items[0].Notice == nil {
		r.t.Fatalf("notices = %+v, want one notice", items)
	}
	return *items[0].Notice
}

func (r *rig) folder(key string) (
	folder fakefolder.Folder,
	found bool,
) {
	return r.host.Folders.Find(spaceID, key)
}

func (r *rig) path(name string) string {
	return filepath.Join(r.t.TempDir(), name)
}

func (r *rig) head() string {
	return r.repo.Git("rev-parse", mainBranch)
}

func requireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	var guestErr problem.Error
	if !errors.As(err, &guestErr) || guestErr.Kind != kind {
		t.Fatalf("err = %v, want kind %s", err, kind)
	}
}

func requireEqual[T comparable](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
