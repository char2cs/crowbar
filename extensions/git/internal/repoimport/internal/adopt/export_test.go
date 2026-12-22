package adopt_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

func RequireRefusal(
	t Failer,
	err error,
	reason string,
) {
	t.Helper()
	var refused reject.RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("err = %v, want refusal %q", err, reason)
	}
	if refused.Reason != reason {
		t.Fatalf("reason = %q, want %q", refused.Reason, reason)
	}
}

func RequireGuestKind(
	t Failer,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}

type Failer interface {
	Helper()
	Fatalf(format string, args ...any)
}

type spaceView struct {
	world *World
}

func (v spaceView) List() []locale.Space {
	return v.world.Spaces
}

func (w *World) List(spaceID string) (
	listed []store.Entry,
	err error,
) {
	if w.ListErr != nil {
		return nil, w.ListErr
	}
	for _, stored := range w.folders[spaceID] {
		listed = append(listed, stored)
	}
	return listed, nil
}

func (w *World) Upsert(
	spaceID string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Entry,
	err error,
) {
	if w.folders[spaceID] == nil {
		w.folders[spaceID] = map[string]store.Entry{}
	}
	current, found := w.folders[spaceID][spec.Key]
	if rev != 0 && rev != current.Rev {
		return store.Entry{}, w.Boom
	}
	if !found {
		w.issued++
		current.ID = fmt.Sprintf("id-%d", w.issued)
	}
	current.Rev++
	current.Spec = spec
	w.folders[spaceID][spec.Key] = current
	return current, nil
}

func (w *World) AllocatePath(
	spaceID string,
	hint string,
) (
	path string,
	err error,
) {
	path = filepath.Join("/home/u/.crowbar/spaces", spaceID, "git", hint+".1")
	w.allocated = append(w.allocated, path)
	return path, nil
}

func (w *World) Create(
	spaceID string,
	folderKey string,
) (
	id string,
	err error,
) {
	if w.ThreadErr != nil {
		return "", w.ThreadErr
	}
	w.Threads = append(w.Threads, folderKey)
	return fmt.Sprintf("thread-%d", len(w.Threads)), nil
}

type threadView struct {
	world *World
}

func (v threadView) Create(
	space string,
	folderKey string,
) (
	id string,
	err error,
) {
	return v.world.Create(space, folderKey)
}

func (v threadView) List(folderKey string) (
	ids []string,
	err error,
) {
	w := v.world
	if w.ThreadListErr != nil {
		return nil, w.ThreadListErr
	}
	for i, placed := range w.Threads {
		if placed == folderKey {
			ids = append(ids, fmt.Sprintf("thread-%d", i+1))
		}
	}
	return ids, nil
}

const (
	Space     = "space-1"
	spaceRoot = "/work"
	RepoPath  = "/work/app"
	RepoKey   = "repo:/work/app"
)

type World struct {
	Boom           error
	Spaces         []locale.Space
	folders        map[string]map[string]store.Entry
	issued         int
	Threads        []string
	Tops           map[string]string
	Verified       map[string]bool
	Head           string
	Local          map[string]bool
	Tracking       map[string]bool
	Holders        map[string]checkout.Holder
	CheckedOut     []string
	Protected      []string
	Owner          []byte
	OwnerErr       error
	Files          map[string][]byte
	StatErr        error
	Stored         [][]byte
	PutErr         error
	Locks          []site.Folder
	Reconciled     []string
	ReconciledKeys []string
	Warnings       []string
	allocated      []string
	AddErr         error
	ThreadErr      error
	ListErr        error
	ThreadListErr  error
	TopErr         error
}

func NewWorld() *World {
	return &World{
		Boom:     errors.New("boom"),
		Spaces:   []locale.Space{{ID: Space, Name: "Main", Root: spaceRoot}},
		folders:  map[string]map[string]store.Entry{},
		Tops:     map[string]string{RepoPath: RepoPath},
		Verified: map[string]bool{},
		Local:    map[string]bool{},
		Tracking: map[string]bool{},
		Holders:  map[string]checkout.Holder{},
		Files:    map[string][]byte{},
	}
}

func (w *World) Service() repoimport.Service {
	return repoimport.New(w.deps())
}

func (w *World) Adder() adopt.Adder {
	return adopt.New(w.spaceSource(), w, w.lookup(), w.creator(), w.finisher())
}

func (w *World) spaceSource() locale.Spaces {
	return spaceView{world: w}
}

func (w *World) lookup() setup.Lookup {
	return setup.NewLookup(w)
}

func (w *World) creator() mint.Creator {
	return mint.New(w.spaceSource(), w.lookup(), threadView{world: w}, w)
}

func (w *World) finisher() adopt.Finisher {
	creator := w.creator()
	sources := []emblem.ImageSource{setup.LogoSource(w), w.OwnerImage}
	protector := guard.New(w, w, w, guard.NewSelector(w, w, w), guard.NewSpecs(w, w), creator)
	return adopt.NewFinisher(creator, stamp.New(sources, w, w, creator), protector, w)
}

func (w *World) deps() setup.Deps {
	return setup.Deps{
		Spaces:     spaceView{world: w},
		Listing:    w,
		Upserts:    w,
		Allocator:  w,
		Icons:      w,
		Threads:    threadView{world: w},
		Repos:      w,
		Branches:   w,
		Checkouts:  w,
		Forge:      w,
		Avatars:    w,
		Files:      w,
		Locks:      w,
		Reconciler: w,
		Logger:     w,
	}
}

func (v spaceView) Get(id string) (
	found locale.Space,
	err error,
) {
	for _, candidate := range v.world.Spaces {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return locale.Space{}, fmt.Errorf("no space %s", id)
}

func (w *World) Get(key string) (stored store.Entry) {
	return w.folders[Space][key]
}

func (w *World) Keys() (keys []string) {
	for key := range w.folders[Space] {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (w *World) Repo(
	t Failer,
	name string,
) {
	t.Helper()
	if _, err := w.Adder().Add(locale.Request{Space: Space, Path: RepoPath, Name: name}); err != nil {
		t.Fatalf("add: %v", err)
	}
}

func (w *World) Add(path string) (
	key string,
	err error,
) {
	return w.Adder().Add(locale.Request{Space: Space, Path: path})
}

func (w *World) Invoke(
	t Failer,
	id string,
	call invocation.Call,
	values string,
) error {
	t.Helper()
	route, found := w.Service().Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = Space
	_, err := route(call, values)
	return err
}

func (w *World) TopLevel(dir string) (
	top string,
	found bool,
	err error,
) {
	top, found = w.Tops[dir]
	return top, found, w.TopErr
}

func (w *World) Verify(
	_ string,
	rev string,
) bool {
	return w.Verified[rev]
}

func (w *World) HeadRef(_ string) (
	ref string,
	found bool,
) {
	return w.Head, w.Head != ""
}

func (w *World) HasLocalBranch(
	_ string,
	branch string,
) (
	exists bool,
	err error,
) {
	return w.Local[branch], nil
}

func (w *World) HasTrackingBranch(
	_ string,
	branch string,
) (
	exists bool,
	err error,
) {
	return w.Tracking[branch], nil
}

func (w *World) ResolveHolder(
	_ string,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	return w.Holders[branch], nil
}

func (w *World) AddExisting(
	_ string,
	path string,
	_ string,
) (
	added checkout.Added,
	err error,
) {
	if w.AddErr != nil {
		return checkout.Added{}, w.AddErr
	}
	w.CheckedOut = append(w.CheckedOut, path)
	return checkout.Added{}, nil
}

func (w *World) ProtectedBranches(_ string) []string {
	return w.Protected
}

func (w *World) PutIcon(image []byte) (
	reference string,
	err error,
) {
	if w.PutErr != nil {
		return "", w.PutErr
	}
	w.Stored = append(w.Stored, image)
	return fmt.Sprintf("image:%d", len(w.Stored)), nil
}

func (w *World) OwnerImage(_ string) (
	image []byte,
	err error,
) {
	return w.Owner, w.OwnerErr
}

func (w *World) Stat(path string) (
	found bool,
	err error,
) {
	_, found = w.Files[path]
	return found, w.StatErr
}

func (w *World) Read(path string) (
	content []byte,
	err error,
) {
	return w.Files[path], nil
}

func (w *World) SyncProtected(locked site.Folder) error {
	w.Locks = append(w.Locks, locked)
	return nil
}

func (w *World) ReconcileRepo(
	spaceID string,
	key string,
) error {
	w.Reconciled = append(w.Reconciled, spaceID)
	w.ReconciledKeys = append(w.ReconciledKeys, key)
	return nil
}

func (w *World) Warn(message string) {
	w.Warnings = append(w.Warnings, message)
}
