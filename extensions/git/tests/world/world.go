package world

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

const (
	Space = "s1"
)

type World struct {
	Host   *fake.Host
	Repo   *fake.Repo
	Router guest.Router
}

func New(t expect.Reporter) *World {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	repo := fake.NewRepo(t)
	if err := host.Fs.Mkdir(repo.Dir()); err != nil {
		t.Fatalf("mirror repository: %v", err)
	}
	routes, err := app.Build(ImportsOver(host, repo))
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return &World{Host: host, Repo: repo, Router: guest.NewRouter(routes)}
}

func (w *World) RepoKey() string {
	return "repo:" + w.Repo.Dir()
}

func (w *World) SeedFolder(
	t expect.Reporter,
	key string,
	path string,
	parent *string,
) (id string) {
	t.Helper()
	spec := fakefolder.Spec{
		SpaceID: Space,
		Key:     key,
		Parent:  parent,
		Path:    &path,
		Style:   fakefolder.Style{Font: "text", Label: key, TitleFrom: "thread"},
		State:   fakefolder.State{Phase: fakefolder.PhaseReady},
	}
	stored, err := w.Host.Folders.Upsert(spec, nil)
	if err != nil {
		t.Fatalf("seed %s: %v", key, err)
	}
	return stored.ID
}

func (w *World) SeedRepo(t expect.Reporter) (id string) {
	t.Helper()
	return w.SeedFolder(t, w.RepoKey(), w.Repo.Dir(), nil)
}

func (w *World) SeedWorktree(
	t expect.Reporter,
	branch string,
) (
	key string,
	id string,
) {
	t.Helper()
	path := filepath.Join(t.TempDir(), branch)
	w.Repo.Git("worktree", "add", path, "-b", branch)
	if err := w.Host.Fs.Mkdir(path); err != nil {
		t.Fatalf("mirror worktree %s: %v", branch, err)
	}
	repoKey := w.RepoKey()
	key = repoKey + "/wt:" + path
	return key, w.SeedFolder(t, key, path, &repoKey)
}

func WorktreePath(key string) string {
	_, path, _ := strings.Cut(key, "/wt:")
	return path
}
