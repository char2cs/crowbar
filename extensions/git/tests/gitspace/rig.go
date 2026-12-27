package gitspace

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	fakethread "github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

const (
	Thread = "thread-1"
	Main   = "main"
	Branch = "feat"
)

type Rig struct {
	*planner.World
	Repo  *fake.Repo
	Host  *fake.Host
	Locks *Locks
	t     *testing.T
}

func New(t *testing.T) (r *Rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	r = &Rig{
		World: planner.New(),
		Repo:  repo,
		Host:  fake.NewHost(t.TempDir()),
		Locks: &Locks{Refused: map[string]bool{}},
		t:     t,
	}
	origin := filepath.Join(t.TempDir(), "origin.git")
	repo.Git("init", "--bare", "--quiet", "--initial-branch="+Main, origin)
	repo.Git("remote", "add", "origin", origin)
	repo.Git("push", "--quiet", "origin", Main)
	r.Seed(r.RepoKey(), "", repo.Dir())
	return r
}

func (r *Rig) Deps() port.Deps {
	scripted := r.World.Deps()
	git := runner{exec: r.Repo.Process()}
	return wire.NewDeps(wire.Ports{
		Folders:     folders{host: r.Host},
		Lister:      worktree.New(listing{git}, r.World, func() []string { return nil }, fake.OwnedWorktrees(), fake.DiskPaths{}),
		Locks:       r.Locks,
		Threads:     threads{host: r.Host},
		Forge:       scripted.Forge,
		Pulls:       scripted.Pulls,
		Runner:      git,
		Decorations: scripted.Decorations,
		Marked:      scripted.Marked,
		Storage:     scripted.Storage,
		Errands:     scripted.Errands,
		Logger:      scripted.Logger,
	})
}

func (r *Rig) RepoKey() string {
	return owner.RepoKey(r.Repo.Dir())
}

func (r *Rig) Seed(
	key string,
	parent string,
	path string,
) {
	r.t.Helper()
	item := fakefolder.Spec{
		SpaceID: planner.Space,
		Key:     key,
		Path:    &path,
		State:   fakefolder.State{Phase: fakefolder.PhaseReady},
	}
	if parent != "" {
		item.Parent = &parent
	}
	if _, err := r.Host.Folders.Upsert(item, nil); err != nil {
		r.t.Fatalf("seed %s: %v", key, err)
	}
}

func (r *Rig) AddBranch() (
	key string,
	path string,
) {
	r.t.Helper()
	path = filepath.Join(r.t.TempDir(), Branch)
	r.Repo.Git("worktree", "add", "--quiet", path, "-b", Branch)
	r.Repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", Branch)
	r.Repo.Git("-C", path, "push", "--quiet", "-u", "origin", Branch)
	key = owner.WorktreeKey(r.Repo.Dir(), path)
	r.Seed(key, r.RepoKey(), path)
	return key, path
}

func (r *Rig) SeedThread(folder string) {
	r.t.Helper()
	r.Host.Threads.Seed(fakethread.Info{ID: Thread, SpaceID: planner.Space, State: "idle"}, folder)
}
