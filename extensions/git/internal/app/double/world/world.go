package world

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/store"
	"github.com/char2cs/crowbar/extensions/git/internal/app/double/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/app/double/system"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
	"go.bytecodealliance.org/cm"
)

const (
	Space = "s1"
)

type World struct {
	Host   *fake.Host
	Repo   *fake.Repo
	Router *guest.Router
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

func ImportsOver(
	host *fake.Host,
	repo *fake.Repo,
) port.Imports {
	spaces := []types.SpaceInfo{{ID: Space, Name: "One", Root: filepath.Dir(repo.Dir())}}
	return port.Imports{
		Call:       surface.CallTable(host.Calls),
		Clock:      surface.ClockTable(host.Clock),
		Constraint: surface.ConstraintTable(host.Constraints),
		Decoration: surface.DecorationTable(host.Decorations),
		Event:      surface.EventTable(host.Events),
		Folder:     store.FolderTable(host.Folders),
		Fs:         system.FsTable(host.Fs),
		Log:        surface.LogTable(host.Log),
		Migration:  store.MigrationTable(host.Migration),
		Net:        system.NetTable(host.Net),
		Operation:  system.OperationTable(host),
		Process:    system.ProcessTable(repo.Process()),
		Random:     random.Imports{Bytes: randomBytes()},
		Setting:    store.SettingTable(host.Settings),
		Space:      store.SpaceTable(spaces, types.ErrorNotFound(Space)),
		Storage:    store.StorageTable(host.Storage),
		Thread:     store.ThreadTable(host.Threads),
	}
}

func randomBytes() func(length uint64) cm.List[uint8] {
	var issued uint8
	return func(length uint64) cm.List[uint8] {
		issued++
		filled := make([]uint8, length)
		for index := range filled {
			filled[index] = issued
		}
		return cm.ToList(filled)
	}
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
	spec := fakefolder.FolderSpec{
		SpaceID: Space,
		Key:     key,
		Parent:  parent,
		Path:    &path,
		Style:   fakefolder.Style{Font: "text", Label: key, TitleFrom: "thread"},
		State:   fakefolder.FolderState{Phase: fakefolder.PhaseReady},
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
	repoKey := w.RepoKey()
	key = repoKey + "/wt:" + path
	return key, w.SeedFolder(t, key, path, &repoKey)
}

func WorktreePath(key string) string {
	_, path, _ := strings.Cut(key, "/wt:")
	return path
}
