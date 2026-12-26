package repoimport_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	worktreeport "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

type store struct {
	folders map[string]spec.Folder
}

func (s *store) List(space string) (
	folders []spec.Folder,
	err error,
) {
	for _, stored := range s.folders {
		folders = append(folders, stored)
	}
	return folders, nil
}

func (s *store) Upsert(
	folderSpec spec.Spec,
	expectedRev *uint64,
) (
	folder spec.Folder,
	err error,
) {
	stored := s.folders[folderSpec.Key]
	stored.Spec = folderSpec
	stored.ID = "id-" + folderSpec.Key
	stored.Rev++
	s.folders[folderSpec.Key] = stored
	return stored, nil
}

type world struct {
	spaces  spaceSource
	store   *store
	threads *threadSource
	git     *runner
	files   noFiles
}

type noFiles struct{}

func (noFiles) Stat(path string) (
	item port.Entry,
	err error,
) {
	return port.Entry{}, problem.Error{Kind: problem.KindNotFound, Message: path}
}

func (noFiles) Remove(path string) error {
	return nil
}

func (noFiles) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	return nil, problem.Error{Kind: problem.KindNotFound, Message: path}
}

func (noFiles) ReadFile(path string) (
	content []byte,
	err error,
) {
	return nil, problem.Error{Kind: problem.KindNotFound, Message: path}
}

func (noFiles) ReadDir(path string) (
	entries []entry.Entry,
	err error,
) {
	return nil, nil
}

type idle struct{}

func (idle) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return "/alloc/" + hint, nil
}

func (idle) PutIcon(image []byte) (
	reference string,
	err error,
) {
	return "icon-1", nil
}

func (idle) HasLocalBranch(
	repo string,
	branch string,
) (
	exists bool,
	err error,
) {
	return false, nil
}

func (idle) HasTrackingBranch(
	repo string,
	branch string,
) (
	exists bool,
	err error,
) {
	return false, nil
}

func (idle) ResolveHolder(
	repo string,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	return checkout.Holder{Kind: checkout.Free}, nil
}

func (idle) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added checkout.Added,
	err error,
) {
	return checkout.Added{}, nil
}

func (idle) ProtectedBranches(cwd string) []string {
	return nil
}

func (idle) OwnerImage(repo string) (
	image []byte,
	err error,
) {
	return nil, nil
}

func (idle) SyncProtected(folder site.Folder) error {
	return nil
}

func (idle) ReconcileRepo(
	space string,
	key string,
) error {
	return nil
}

func (idle) Refresh(
	space string,
	key string,
) error {
	return nil
}

func (idle) Warn(message string) {}

func newWorld() *world {
	return &world{
		spaces:  spaceSource{spaces: []hostspace.Space{{ID: "space-1", Name: "Main", Root: "/work"}}},
		store:   &store{folders: map[string]spec.Folder{}},
		threads: &threadSource{},
		git:     &runner{result: cli.Result{Stdout: "/work/app\n"}},
	}
}

func (w *world) service() repoimport.Service {
	return repoimport.New(wire.NewDeps(w.ports()))
}

func (w *world) ports() wire.Ports {
	return wire.Ports{
		Spaces:     w.spaces,
		Listing:    wirefolder.NewListing(w.store),
		Upserts:    wirefolder.NewUpserts(w.store),
		Allocator:  idle{},
		Icons:      idle{},
		Threads:    w.threads,
		Git:        w.git,
		Worktrees:  lister{entries: []checkout.Entry{{Path: "/work/app", Branch: "main"}}},
		Branches:   idle{},
		Checkouts:  idle{},
		Forge:      idle{},
		Avatars:    idle{},
		Files:      w.files,
		Locks:      idle{},
		Reconciler: idle{},
		Logger:     idle{},
	}
}

type importCase struct {
	name    string
	path    string
	label   string
	wantKey string
	wantErr string
	top     string
}

func checkImport(
	t *testing.T,
	tc importCase,
) {
	t.Helper()
	w := newWorld()
	w.git.result = cli.Result{Stdout: tc.top + "\n"}
	values := fmt.Sprintf(`{"path":%q,"name":%q}`, tc.path, tc.label)
	_, err := w.service().Actions()[repoimport.ActionAddRepo](invocation.Call{SpaceID: "space-1"}, values)
	if tc.wantErr != "" {
		refused := problem.AsError(err)
		if refused.Kind != problem.KindRefused || refused.Message != tc.wantErr {
			t.Fatalf("err = %v, want refusal %q", err, tc.wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	key := tc.wantKey
	stored := w.store.folders[key].Spec
	if stored.Style.Label != tc.label {
		t.Fatalf("label = %q, want %q", stored.Style.Label, tc.label)
	}
	if stored.ForThread == nil || *stored.ForThread != "thread-1" {
		t.Fatalf("for-thread = %v, want thread-1", stored.ForThread)
	}
	want := []state.Spec{{SpaceID: "space-1", Folder: key}}
	if !reflect.DeepEqual(w.threads.specs, want) {
		t.Fatalf("threads = %+v, want %+v", w.threads.specs, want)
	}
}

func TestImportThroughTheServiceStoresTheRepoWithItsOwningThread(t *testing.T) {
	cases := []importCase{
		{"inside the space", "/work/app", "Shop", "repo:/work/app", "", "/work/app"},
		{"outside the space", "/elsewhere/app", "", "", "Not inside this Space", "/elsewhere/app"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkImport(t, tc) })
	}
}

type machineGit struct{}

func (machineGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	command := exec.CommandContext(context.Background(), "git", args...)
	command.Dir = dir
	out, err := command.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return cli.Result{ExitCode: exit.ExitCode(), Stderr: string(exit.Stderr)}, nil
	}
	return cli.Result{Stdout: string(out)}, err
}

type machineWorktreeGit struct{}

func (machineWorktreeGit) Run(request worktreeport.Request) (
	result worktreeport.Result,
	err error,
) {
	ran, err := machineGit{}.Run(request.Cwd, request.Args...)
	return worktreeport.Result{Stdout: ran.Stdout, Stderr: ran.Stderr, ExitCode: ran.ExitCode}, err
}

type linkedDisk struct {
	base string
}

func newLinkedDisk(t *testing.T) (
	disk linkedDisk,
) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	disk = linkedDisk{base: base}
	initRepo(t, filepath.Join(base, "space", "app", "src"), filepath.Join(base, "space", "app"))
	initRepo(t, filepath.Join(base, "elsewhere"), filepath.Join(base, "elsewhere"))
	linkDir(t, filepath.Join(base, "space"), filepath.Join(base, "shortcut"))
	linkDir(t, base, filepath.Join(base, "link"))
	linkDir(t, filepath.Join(base, "elsewhere"), filepath.Join(base, "space", "escape"))
	linkDir(t, filepath.Join(base, "space", "app"), filepath.Join(base, "inward"))
	return disk
}

func initRepo(
	t *testing.T,
	dir string,
	top string,
) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ran, err := machineGit{}.Run(top, "init", "-q")
	if err != nil || ran.ExitCode != 0 {
		t.Fatalf("init %s: %v %s", top, err, ran.Stderr)
	}
}

func linkDir(
	t *testing.T,
	target string,
	link string,
) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestImportJudgesWhereTheRepositoryReallyIs(t *testing.T) {
	disk := newLinkedDisk(t)
	inside := map[string]string{
		"the real path":                         "space/app",
		"a link to the space":                   "shortcut/app",
		"a link to a parent of the space":       "link/space/app/src",
		"a link from outside to the repository": "inward",
	}
	for name, path := range inside {
		t.Run(name, func(t *testing.T) {
			assertImported(t, disk.base, "space", path)
		})
	}
	linked := map[string]string{
		"a linked root and its own spelling":   "shortcut/app",
		"a linked root and the real spelling":  "space/app",
		"a linked root and a subfolder of one": "space/app/src",
	}
	for name, path := range linked {
		t.Run(name, func(t *testing.T) {
			assertImported(t, disk.base, "shortcut", path)
		})
	}
	outside := map[string]string{
		"a link inside points outside":           "space/escape",
		"outside the space":                      "elsewhere",
		"a folder outside that is no repository": "nowhere",
	}
	for name, path := range outside {
		t.Run(name, func(t *testing.T) {
			_, direct := addByPath(disk.base, "space", path)
			_, throughALink := addByPath(disk.base, "shortcut", path)

			assertOutside(t, direct)
			assertOutside(t, throughALink)
		})
	}
}

func addByPath(
	base string,
	root string,
	path string,
) (
	w *world,
	err error,
) {
	w = newWorld()
	w.spaces = spaceSource{spaces: []hostspace.Space{{ID: "space-1", Name: "Main", Root: filepath.Join(base, root)}}}
	ports := w.ports()
	roots := func() []string { return []string{filepath.Join(base, root)} }
	ports.Git = machineGit{}
	ports.Worktrees = worktree.New(machineWorktreeGit{}, idle{}, roots, fake.OwnedWorktrees(), fake.DiskPaths{})
	values := fmt.Sprintf(`{"path":%q,"name":"Shop"}`, filepath.Join(base, path))
	actions := repoimport.New(wire.NewDeps(ports)).Actions()

	_, err = actions[repoimport.ActionAddRepo](invocation.Call{SpaceID: "space-1"}, values)
	return w, err
}

func assertImported(
	t *testing.T,
	base string,
	root string,
	path string,
) {
	t.Helper()
	w, err := addByPath(base, root, path)
	key := "repo:" + filepath.Join(base, root, "app")
	if _, found := w.store.folders[key]; err != nil || !found {
		t.Fatalf("err = %v, folders = %v, want %s", err, w.store.folders, key)
	}
}

func assertOutside(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err == nil || !strings.HasPrefix(problem.AsError(err).Message, "Not inside this Space") {
		t.Fatalf("err = %v, want outside the Space", err)
	}
}

type spaceSource struct {
	spaces []hostspace.Space
}

func (s spaceSource) Get(id string) (
	space hostspace.Space,
	err error,
) {
	for _, candidate := range s.spaces {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return hostspace.Space{}, errBoom
}

func (s spaceSource) List() []hostspace.Space {
	return s.spaces
}

type threadSource struct {
	specs  []state.Spec
	err    error
	listed []state.Thread
}

func (s *threadSource) Create(folderSpec state.Spec) (
	id string,
	err error,
) {
	s.specs = append(s.specs, folderSpec)
	return "thread-1", s.err
}

func (s *threadSource) List(folder string) (
	listed []state.Thread,
	err error,
) {
	return s.listed, s.err
}

type runner struct {
	result cli.Result
	err    error
	calls  [][]string
}

func (r *runner) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	r.calls = append(r.calls, append([]string{dir}, args...))
	return r.result, r.err
}

type lister struct {
	entries []checkout.Entry
	err     error
}

func (l lister) List(repo string) (
	entries []checkout.Entry,
	err error,
) {
	return l.entries, l.err
}

var errBoom = errors.New("boom")

func (l lister) Spelled(
	_ string,
	_ string,
	path string,
) (
	spelled string,
	err error,
) {
	return path, nil
}
