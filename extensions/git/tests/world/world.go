package world

import (
	"os"
	"path/filepath"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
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
	Guest  guest.Router
	Router guest.Router
	Listed int
	Root   string
	Stored string
}

func New(t expect.Reporter) (built *World) {
	t.Helper()
	repo := fake.NewRepo(t)
	return storedAs(t, repo, filepath.Dir(repo.Dir()), repo.Dir())
}

func NewBehindALink(t expect.Reporter) (built *World) {
	t.Helper()
	repo := fake.NewRepo(t)
	root := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Dir(repo.Dir()), root); err != nil {
		t.Fatalf("link the Space: %v", err)
	}
	return storedAs(t, repo, root, filepath.Join(root, filepath.Base(repo.Dir())))
}

func storedAs(
	t expect.Reporter,
	repo *fake.Repo,
	root string,
	stored string,
) (
	built *World,
) {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	if err := host.Fs.Mkdir(stored); err != nil {
		t.Fatalf("mirror repository: %v", err)
	}
	built = &World{Host: host, Repo: repo, Root: root, Stored: stored}
	imports := ImportsOver(host, repo)
	imports.Space = SpaceTable([]types.SpaceInfo{{ID: Space, Name: "One", Root: root}}, types.ErrorNotFound(Space))
	list := imports.Folder.List
	imports.Folder.List = func(spaceID string) cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error] {
		built.Listed++
		return list(spaceID)
	}
	routes, err := app.Build(imports)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	built.Guest = guest.NewRouter(routes)
	built.Router = delivery{Router: built.Guest, host: host}
	return built
}

func (w *World) RepoKey() string {
	return "repo:" + w.Stored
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
	return w.SeedFolder(t, w.RepoKey(), w.Stored, nil)
}

func (w *World) SeedWorktree(
	t expect.Reporter,
	branch string,
) (
	key string,
	id string,
) {
	t.Helper()
	path := filepath.Join(w.worktrees(t), branch)
	w.Repo.Git("worktree", "add", path, "-b", branch)
	if err := w.Host.Fs.Mkdir(path); err != nil {
		t.Fatalf("mirror worktree %s: %v", branch, err)
	}
	repoKey := w.RepoKey()
	key = repoKey + "/wt:" + path
	return key, w.SeedFolder(t, key, path, &repoKey)
}

func (w *World) worktrees(t expect.Reporter) string {
	t.Helper()
	if w.Stored == w.Repo.Dir() {
		return t.TempDir()
	}
	return w.Root
}

func WorktreePath(key string) string {
	_, path, _ := strings.Cut(key, "/wt:")
	return path
}
