package repoimport_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	space     = "space-1"
	spaceRoot = "/work"
	repoPath  = "/work/app"
	repoKey   = "repo:/work/app"
)

var errBoom = errors.New("boom")

type world struct {
	spaces         []repoimport.Space
	folders        map[string]map[string]store.Stored
	issued         int
	threads        []string
	tops           map[string]string
	verified       map[string]bool
	head           string
	local          map[string]bool
	tracking       map[string]bool
	holders        map[string]worktree.Holder
	checkedOut     []string
	protected      []string
	owner          []byte
	ownerErr       error
	files          map[string][]byte
	statErr        error
	stored         [][]byte
	putErr         error
	locks          []lock.Folder
	reconciled     []string
	reconciledKeys []string
	warnings       []string
	allocated      []string
	addErr         error
	threadErr      error
	listErr        error
	threadListErr  error
	topErr         error
}

func newWorld() *world {
	return &world{
		spaces:   []repoimport.Space{{ID: space, Name: "Main", Root: spaceRoot}},
		folders:  map[string]map[string]store.Stored{},
		tops:     map[string]string{repoPath: repoPath},
		verified: map[string]bool{},
		local:    map[string]bool{},
		tracking: map[string]bool{},
		holders:  map[string]worktree.Holder{},
		files:    map[string][]byte{},
	}
}

func (w *world) service() *repoimport.Service {
	return repoimport.New(repoimport.Deps{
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
	})
}

type spaceView struct {
	world *world
}

func (v spaceView) List() []repoimport.Space {
	return v.world.spaces
}

func (v spaceView) Get(id string) (
	found repoimport.Space,
	err error,
) {
	for _, candidate := range v.world.spaces {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return repoimport.Space{}, fmt.Errorf("no space %s", id)
}

func (w *world) List(spaceID string) (
	listed []store.Stored,
	err error,
) {
	if w.listErr != nil {
		return nil, w.listErr
	}
	for _, stored := range w.folders[spaceID] {
		listed = append(listed, stored)
	}
	return listed, nil
}

func (w *world) Upsert(
	spaceID string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Stored,
	err error,
) {
	if w.folders[spaceID] == nil {
		w.folders[spaceID] = map[string]store.Stored{}
	}
	current, found := w.folders[spaceID][spec.Key]
	if rev != 0 && rev != current.Rev {
		return store.Stored{}, errBoom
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

func (w *world) AllocatePath(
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

func (w *world) PutIcon(image []byte) (
	reference string,
	err error,
) {
	if w.putErr != nil {
		return "", w.putErr
	}
	w.stored = append(w.stored, image)
	return fmt.Sprintf("image:%d", len(w.stored)), nil
}

func (w *world) Create(
	spaceID string,
	folderKey string,
) (
	id string,
	err error,
) {
	if w.threadErr != nil {
		return "", w.threadErr
	}
	w.threads = append(w.threads, folderKey)
	return fmt.Sprintf("thread-%d", len(w.threads)), nil
}

type threadView struct {
	world *world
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
	if w.threadListErr != nil {
		return nil, w.threadListErr
	}
	for i, placed := range w.threads {
		if placed == folderKey {
			ids = append(ids, fmt.Sprintf("thread-%d", i+1))
		}
	}
	return ids, nil
}

func (w *world) TopLevel(dir string) (
	top string,
	found bool,
	err error,
) {
	top, found = w.tops[dir]
	return top, found, w.topErr
}

func (w *world) Verify(
	_ string,
	rev string,
) bool {
	return w.verified[rev]
}

func (w *world) HeadRef(_ string) (
	ref string,
	found bool,
) {
	return w.head, w.head != ""
}

func (w *world) HasLocalBranch(
	_ string,
	branch string,
) (
	exists bool,
	err error,
) {
	return w.local[branch], nil
}

func (w *world) HasTrackingBranch(
	_ string,
	branch string,
) (
	exists bool,
	err error,
) {
	return w.tracking[branch], nil
}

func (w *world) ResolveHolder(
	_ string,
	branch string,
) (
	holder worktree.Holder,
	err error,
) {
	return w.holders[branch], nil
}

func (w *world) AddExisting(
	_ string,
	path string,
	_ string,
) (
	added worktree.Added,
	err error,
) {
	if w.addErr != nil {
		return worktree.Added{}, w.addErr
	}
	w.checkedOut = append(w.checkedOut, path)
	return worktree.Added{}, nil
}

func (w *world) ProtectedBranches(_ string) []string {
	return w.protected
}

func (w *world) OwnerImage(_ string) (
	image []byte,
	err error,
) {
	return w.owner, w.ownerErr
}

func (w *world) Stat(path string) (
	found bool,
	err error,
) {
	_, found = w.files[path]
	return found, w.statErr
}

func (w *world) Read(path string) (
	content []byte,
	err error,
) {
	return w.files[path], nil
}

func (w *world) SyncProtected(locked lock.Folder) error {
	w.locks = append(w.locks, locked)
	return nil
}

func (w *world) ReconcileRepo(
	spaceID string,
	key string,
) error {
	w.reconciled = append(w.reconciled, spaceID)
	w.reconciledKeys = append(w.reconciledKeys, key)
	return nil
}

func (w *world) Warn(message string) {
	w.warnings = append(w.warnings, message)
}

func (w *world) get(key string) (stored store.Stored) {
	return w.folders[space][key]
}

func (w *world) keys() (keys []string) {
	for key := range w.folders[space] {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (w *world) repo(
	t *testing.T,
	name string,
) {
	t.Helper()
	if _, err := w.service().Add(repoimport.Request{Space: space, Path: repoPath, Name: name}); err != nil {
		t.Fatalf("add: %v", err)
	}
}

func (w *world) add(path string) (
	key string,
	err error,
) {
	return w.service().Add(repoimport.Request{Space: space, Path: path})
}

func requireRefusal(
	t *testing.T,
	err error,
	reason string,
) {
	t.Helper()
	var refused repoimport.RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("err = %v, want refusal %q", err, reason)
	}
	if refused.Reason != reason {
		t.Fatalf("reason = %q, want %q", refused.Reason, reason)
	}
}

func TestNewServesAnImportedRepo(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	if got := w.get(repoKey).Spec.Style.Label; got != "app" {
		t.Fatalf("label = %q", got)
	}
}
