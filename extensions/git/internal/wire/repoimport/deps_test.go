package repoimport_test

import (
	"errors"
	"fmt"
	"reflect"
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
	return repoimport.New(wire.NewDeps(wire.Ports{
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
	}))
}

type importCase struct {
	name    string
	path    string
	label   string
	wantKey string
	wantErr string
}

func checkImport(
	t *testing.T,
	tc importCase,
) {
	t.Helper()
	w := newWorld()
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
		{"inside the space", "/work/app", "Shop", "repo:/work/app", ""},
		{"outside the space", "/elsewhere/app", "", "", "Not inside this Space"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkImport(t, tc) })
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
