package rig

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	SpaceID     = "space-1"
	ThreadID    = "thread-1"
	TurnID      = "turn-1"
	CutValues   = `{"branch":"feat"}`
	GitTemplate = "git"
)

type Rig struct {
	T         *testing.T
	Repo      *fake.Repo
	Host      *fake.Host
	Notices   recordedNotices
	Locks     lockChecker
	Listing   StoredFolders
	Refresher *refreshedFolders
	Log       *silentLogger
	Ports     wire.Ports
}

func New(t *testing.T) (r *Rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := execGit{exec: repo.Process()}
	turn := fake.TurnInfo{ID: TurnID}
	host.Threads.Seed(fake.ThreadInfo{ID: ThreadID, SpaceID: SpaceID, State: "idle", LastTurn: &turn}, "")
	r = &Rig{
		T:         t,
		Repo:      repo,
		Host:      host,
		Notices:   recordedNotices{ByThread: map[string]branchout.Notice{}},
		Locks:     lockChecker{Refused: map[string]bool{}},
		Refresher: &refreshedFolders{},
		Log:       &silentLogger{},
	}
	r.Ports = wire.Ports{
		Threads:    hostThreads{host: host},
		Notices:    r.Notices,
		Folders:    hostFolders{host: host},
		Allocator:  hostFolders{host: host},
		Git:        git,
		Worktrees:  worktree.New(worktreeRunner{git: git}, r.Log, func() []string { return []string{filepath.Dir(t.TempDir())} }),
		Operations: hostOperations{host: host},
		Names:      fixedNames{short: "aaaa1111"},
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
	return folder.RepoKey(r.Repo.Dir())
}

func (r *Rig) Call() guest.Call {
	return guest.Call{SpaceID: SpaceID, FolderKey: r.RepoKey(), ThreadID: ThreadID, CWD: r.Repo.Dir()}
}

func (r *Rig) Queue() (
	key string,
	path string,
) {
	r.T.Helper()
	path = filepath.Join(r.T.TempDir(), "feat")
	key = folder.WorktreeKey(r.Repo.Dir(), path)
	turn := fake.TurnInfo{ID: TurnID}
	r.Host.Threads.Seed(fake.ThreadInfo{ID: ThreadID, SpaceID: SpaceID, State: "idle", LastTurn: &turn, PendingMove: &key}, "")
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
