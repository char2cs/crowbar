package world

import (
	"path/filepath"
	"slices"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	witspaces "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/spaces"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	fakecall "github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	fakeclock "github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	fakeconstraint "github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	fakeevent "github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	fakefs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	fakemigration "github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	fakenet "github.com/char2cs/crowbar/extensions/git/internal/fake/net"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	fakesetting "github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	fakestorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	fakethread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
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
		Call:       fakecall.Table(host.Calls),
		Clock:      fakeclock.Table(host.Clock),
		Constraint: fakeconstraint.Table(host.Constraints),
		Decoration: fakedecoration.Table(host.Decorations),
		Event:      fakeevent.Table(host.Events),
		Folder:     fakefolder.Table(host.Folders),
		Fs:         fakefs.Table(host.Fs),
		Log:        fakelog.Table(host.Log),
		Migration:  fakemigration.Table(host.Migration),
		Net:        fakenet.Table(host.Net),
		Operation:  fake.OperationTable(host),
		Process:    fakeprocess.Table(repo.Process()),
		Random:     random.Imports{Bytes: randomBytes()},
		Setting:    fakesetting.Table(host.Settings),
		Space:      SpaceTable(spaces, types.ErrorNotFound(Space)),
		Storage:    fakestorage.Table(host.Storage),
		Thread:     fakethread.Table(host.Threads),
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
	repoKey := w.RepoKey()
	key = repoKey + "/wt:" + path
	return key, w.SeedFolder(t, key, path, &repoKey)
}

func WorktreePath(key string) string {
	_, path, _ := strings.Cut(key, "/wt:")
	return path
}

func SpaceTable(
	known []types.SpaceInfo,
	failure types.Error,
) space.Imports {
	return space.Imports{
		Get: func(id string) cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error] {
			index := slices.IndexFunc(known, func(info types.SpaceInfo) bool {
				return info.ID == id
			})
			if index < 0 {
				return cm.Err[cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]](failure)
			}
			return cm.OK[cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]](known[index])
		},
		List: func() cm.List[types.SpaceInfo] {
			return cm.ToList(known)
		},
	}
}
