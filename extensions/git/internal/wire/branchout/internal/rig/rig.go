package rig

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig/exec"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig/host"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig/script"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	SpaceID   = "space-1"
	ThreadID  = "thread-1"
	TurnID    = "turn-1"
	CutValues = `{"branch":"feat"}`
)

type Rig struct {
	T         *testing.T
	Repo      *fake.Repo
	Host      *fake.Host
	Notices   script.Notices
	Locks     script.Lock
	Listing   script.Listing
	Refresher *script.Refresh
	Log       *script.Logger
	Ports     wire.Ports
}

func New(t *testing.T) (r *Rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	h := fake.NewHost(t.TempDir())
	git := exec.Git{Exec: repo.Process()}
	turn := domainturn.TurnInfo{ID: TurnID}
	h.Threads.Seed(domainthread.ThreadInfo{ID: ThreadID, SpaceID: SpaceID, State: "idle", LastTurn: &turn}, "")
	r = &Rig{
		T:         t,
		Repo:      repo,
		Host:      h,
		Notices:   script.Notices{ByThread: map[string]notice.Notice{}},
		Locks:     script.Lock{Refused: map[string]bool{}},
		Refresher: &script.Refresh{},
		Log:       &script.Logger{},
	}
	r.Ports = wire.Ports{
		Threads:    host.Threads{Host: h},
		Notices:    r.Notices,
		Folders:    host.Folders{Host: h},
		Allocator:  host.Folders{Host: h},
		Git:        git,
		Worktrees:  worktree.New(exec.Worktree{Git: git}, r.Log, func() []string { return []string{filepath.Dir(t.TempDir())} }),
		Operations: host.Operations{Host: h},
		Names:      script.Names{Name: "aaaa1111"},
		Locks:      r.Locks,
		Listing:    r.Listing,
		Refresher:  r.Refresher,
		Logger:     r.Log,
	}
	return r
}

func (r *Rig) Deps() branchout.Deps {
	r.Ports.Locks = r.Locks
	r.Ports.Listing = r.Listing
	return wire.NewDeps(r.Ports)
}

func (r *Rig) RepoKey() string {
	return owner.RepoKey(r.Repo.Dir())
}

func (r *Rig) Call() invocation.Call {
	return invocation.Call{SpaceID: SpaceID, FolderKey: r.RepoKey(), ThreadID: ThreadID, CWD: r.Repo.Dir()}
}

func (r *Rig) Queue() (
	key string,
	path string,
) {
	r.T.Helper()
	path = filepath.Join(r.T.TempDir(), "feat")
	key = owner.WorktreeKey(r.Repo.Dir(), path)
	turn := domainturn.TurnInfo{ID: TurnID}
	r.Host.Threads.Seed(domainthread.ThreadInfo{ID: ThreadID, SpaceID: SpaceID, State: "idle", LastTurn: &turn, PendingMove: &key}, "")
	return key, path
}

func RequireEqual[T comparable](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
