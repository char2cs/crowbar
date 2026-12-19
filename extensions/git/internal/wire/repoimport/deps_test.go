package repoimport_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/reject"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type store struct {
	folders map[string]domainfolder.Folder
}

func (s *store) List(space string) (
	folders []domainfolder.Folder,
	err error,
) {
	for _, stored := range s.folders {
		folders = append(folders, stored)
	}
	return folders, nil
}

func (s *store) Upsert(
	spec domainfolder.Spec,
	expectedRev *uint64,
) (
	folder domainfolder.Folder,
	err error,
) {
	stored := s.folders[spec.Key]
	stored.Spec = spec
	stored.ID = "id-" + spec.Key
	stored.Rev++
	s.folders[spec.Key] = stored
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
	entry file.Entry,
	err error,
) {
	return file.Entry{}, problem.Error{Kind: problem.KindNotFound, Message: path}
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
	entries []fs.Entry,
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
	holder worktree.Holder,
	err error,
) {
	return worktree.Holder{Kind: worktree.Free}, nil
}

func (idle) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added worktree.Added,
	err error,
) {
	return worktree.Added{}, nil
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

func (idle) Warn(message string) {}

func newWorld() *world {
	return &world{
		spaces:  spaceSource{spaces: []hostspace.Space{{ID: "space-1", Name: "Main", Root: "/work"}}},
		store:   &store{folders: map[string]domainfolder.Folder{}},
		threads: &threadSource{},
		git:     &runner{result: cli.Result{Stdout: "/work/app\n"}},
	}
}

func (w *world) service() *repoimport.Service {
	return repoimport.New(wire.NewDeps(wire.Ports{
		Spaces:     w.spaces,
		Listing:    wirefolder.NewListing(w.store),
		Upserts:    wirefolder.NewUpserts(w.store),
		Allocator:  idle{},
		Icons:      idle{},
		Threads:    w.threads,
		Git:        w.git,
		Worktrees:  lister{entries: []worktree.Entry{{Path: "/work/app", Branch: "main"}}},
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
	w := newWorld()
	key, err := w.service().Add(locale.Request{Space: "space-1", Path: tc.path, Name: tc.label})
	var refused reject.RefusedError
	if tc.wantErr != "" {
		if !errors.As(err, &refused) || refused.Reason != tc.wantErr {
			t.Fatalf("err = %v, want refusal %q", err, tc.wantErr)
		}
		return
	}
	if err != nil || key != tc.wantKey {
		t.Fatalf("add = (%q, %v), want (%q, nil)", key, err, tc.wantKey)
	}
	stored := w.store.folders[key].Spec
	if stored.Style.Label != tc.label {
		t.Fatalf("label = %q, want %q", stored.Style.Label, tc.label)
	}
	if stored.ForThread == nil || *stored.ForThread != "thread-1" {
		t.Fatalf("for-thread = %v, want thread-1", stored.ForThread)
	}
	want := []domainthread.Spec{{SpaceID: "space-1", Folder: key}}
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
	specs  []domainthread.Spec
	err    error
	listed []domainthread.Thread
}

func (s *threadSource) Create(spec domainthread.Spec) (
	id string,
	err error,
) {
	s.specs = append(s.specs, spec)
	return "thread-1", s.err
}

func (s *threadSource) List(folder string) (
	listed []domainthread.Thread,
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
	entries []worktree.Entry
	err     error
}

func (l lister) List(repo string) (
	entries []worktree.Entry,
	err error,
) {
	return l.entries, l.err
}

var errBoom = errors.New("boom")
