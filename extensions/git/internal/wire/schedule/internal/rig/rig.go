package rig

import (
	"path/filepath"
	"testing"

	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig/exec"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig/host"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig/script"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	SpaceID    = "space-1"
	ThreadID   = "thread-1"
	ReviewChip = "thread-header.chips"
	MainBranch = "main"
	FeatBranch = "feat"
)

type Rig struct {
	T      *testing.T
	Repo   *fake.Repo
	Host   *fake.Host
	git    exec.Git
	Forge  *script.Forge
	Locks  script.Lock
	log    *script.Log
	marked script.Marked
	ports  wire.Ports
}

func New(t *testing.T) (r *Rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	h := fake.NewHost(t.TempDir())
	git := exec.Git{Exec: repo.Process()}
	log := &script.Log{}
	r = &Rig{
		T:      t,
		Repo:   repo,
		Host:   h,
		git:    git,
		Forge:  &script.Forge{Pulls: map[string]*pr.PullRequest{}},
		Locks:  script.Lock{Refused: map[string]bool{}},
		log:    log,
		marked: script.Marked{ByFolder: map[string][]string{}},
	}
	service := decorate.New(decorate.Deps{Decorations: host.Screen{Host: h}, Settings: setting.NewSettings(), Marked: r.marked})
	r.ports = wire.Ports{
		Folders:     host.Folders{Host: h},
		Lister:      worktree.New(exec.Worktree{Git: git}, r.log, func() []string { return nil }),
		Threads:     host.Threads{Host: h},
		Forge:       r.Forge,
		Runner:      exec.Runner{Git: git},
		Statuses:    status.New(git),
		Decorating:  service,
		Decorations: host.ScheduleScreen{Host: h},
		Marked:      r.marked,
		Storage:     &script.Storage{},
		Logger:      log,
	}
	origin := filepath.Join(t.TempDir(), "origin.git")
	repo.Git("init", "--bare", "--quiet", "--initial-branch="+MainBranch, origin)
	repo.Git("remote", "add", "origin", origin)
	repo.Git("push", "--quiet", "origin", MainBranch)
	r.Seed(owner.RepoKey(repo.Dir()), "", repo.Dir(), "repo")
	return r
}

func (r *Rig) Deps() port.Deps {
	r.ports.Locks = r.Locks
	return wire.NewDeps(r.ports)
}

func (r *Rig) Service() *schedule.Service {
	return schedule.New(r.Deps())
}

func (r *Rig) RepoKey() string {
	return owner.RepoKey(r.Repo.Dir())
}

func (r *Rig) Seed(
	key string,
	parent string,
	path string,
	label string,
) {
	r.T.Helper()
	spec := domainfolder.Spec{
		SpaceID: SpaceID,
		Key:     key,
		Path:    &path,
		Style:   domainfolder.Style{Label: label},
		State:   domainfolder.State{Phase: domainfolder.PhaseReady},
	}
	if parent != "" {
		spec.Parent = &parent
	}
	if _, err := r.Host.Folders.Upsert(spec, nil); err != nil {
		r.T.Fatalf("seed %s: %v", key, err)
	}
}

func (r *Rig) Branch(
	name string,
	parent string,
) (
	key string,
	path string,
) {
	r.T.Helper()
	path = filepath.Join(r.T.TempDir(), name)
	r.Repo.Git("worktree", "add", "--quiet", path, "-b", name)
	r.Repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", name)
	r.Repo.Git("-C", path, "push", "--quiet", "-u", "origin", name)
	key = owner.WorktreeKey(r.Repo.Dir(), path)
	r.Seed(key, parent, path, name)
	return key, path
}

func (r *Rig) Thread(folderKey string) {
	r.T.Helper()
	r.Host.Threads.Seed(domainthread.Info{ID: ThreadID, SpaceID: SpaceID, State: "idle"}, folderKey)
}

func (r *Rig) Chips() (shown []decoration.Chip) {
	r.T.Helper()
	for _, item := range r.Host.Decorations.Get(view.Target{Kind: view.TargetThread, ID: ThreadID}, ReviewChip) {
		shown = append(shown, *item.Chip)
	}
	return shown
}

func (r *Rig) ReviewIcon() string {
	r.T.Helper()
	for _, chip := range r.Chips() {
		if chip.Action != nil && chip.Icon != nil {
			return *chip.Icon
		}
	}
	return ""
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
