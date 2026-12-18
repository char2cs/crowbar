package branchimport_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	space     = "space-1"
	spaceRoot = "/work"
	repoPath  = "/work/app"
	repoKey   = "repo:/work/app"
	pending   = "thread-pending"
	main      = "main"
)

var errBoom = errors.New("boom")

type started struct {
	kind   string
	label  string
	folder string
	thread string
}

type created struct {
	repo   string
	path   string
	branch string
}

type world struct {
	folders         map[string]folder.Stored
	issued          int
	order           []string
	threads         []string
	started         []started
	states          []string
	succeeded       int
	failed          []string
	created         []created
	existing        []created
	createErr       map[string]error
	existingErr     error
	holders         map[string]worktree.Holder
	tips            map[string]string
	tipErr          error
	detached        []string
	detachErr       error
	remote          []string
	remoteErr       error
	protected       []string
	links           []forge.PRLink
	defaultName     string
	locks           []site.Folder
	lockErr         error
	actions         map[string][]action.State
	warnings        []string
	allocated       []string
	threadErr       error
	startErr        error
	listErr         error
	upsertFailAt    map[string]bool
	allocateErr     error
	allocateFailFor string
}

func newWorld() *world {
	return &world{
		folders:     map[string]folder.Stored{repoKey: {ID: "id-repo", Rev: 1, Spec: folder.Spec{Key: repoKey}}},
		createErr:   map[string]error{},
		holders:     map[string]worktree.Holder{},
		tips:        map[string]string{},
		actions:     map[string][]action.State{},
		defaultName: main,
	}
}

func (w *world) service() *branchimport.Service {
	return branchimport.New(branchimport.Deps{
		Listing:    w,
		Upserts:    w,
		Allocator:  w,
		Threads:    w,
		Operations: w,
		Checkouts:  checkouts{world: w},
		Holders:    w,
		Tips:       w,
		Detacher:   w,
		Remotes:    w,
		Forge:      w,
		Defaults:   w,
		Locks:      w,
		Actions:    w,
		Logger:     w,
	})
}

func (w *world) List(_ string) (
	listed []folder.Stored,
	err error,
) {
	if w.listErr != nil {
		return nil, w.listErr
	}
	for _, stored := range w.folders {
		listed = append(listed, stored)
	}
	return listed, nil
}

func (w *world) Upsert(
	_ string,
	spec folder.Spec,
	rev uint64,
) (
	stored folder.Stored,
	err error,
) {
	current, found := w.folders[spec.Key]
	if rev != 0 && rev != current.Rev {
		return folder.Stored{}, fmt.Errorf("stale revision %d for %s", rev, spec.Key)
	}
	if w.upsertFailAt[string(spec.State.Phase)] {
		return folder.Stored{}, errBoom
	}
	if !found {
		w.issued++
		current.ID = fmt.Sprintf("id-%d", w.issued)
	}
	current.Rev++
	current.Spec = spec
	w.folders[spec.Key] = current
	w.order = append(w.order, spec.Key+"="+string(spec.State.Phase))
	return current, nil
}

func (w *world) AllocatePath(
	_ string,
	hint string,
) (
	path string,
	err error,
) {
	if w.allocateErr != nil || hint == w.allocateFailFor {
		return "", errBoom
	}
	path = filepath.Join(spaceRoot, ".spaces", hint+".1")
	w.allocated = append(w.allocated, path)
	return path, nil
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
	w.threads = append(w.threads, spaceID+":"+folderKey)
	return fmt.Sprintf("thread-%d", len(w.threads)), nil
}

func (w *world) Start(
	kind string,
	label string,
	folderKey *string,
	thread *string,
) (
	operation branchimport.Operation,
	err error,
) {
	if w.startErr != nil {
		return nil, w.startErr
	}
	w.started = append(w.started, started{kind: kind, label: label, folder: deref(folderKey), thread: deref(thread)})
	return operationView{world: w}, nil
}

type operationView struct {
	world *world
}

func (o operationView) SaveState(state string) {
	o.world.states = append(o.world.states, state)
}

func (o operationView) Succeed() error {
	o.world.succeeded++
	return nil
}

func (o operationView) Fail(reason string) error {
	o.world.failed = append(o.world.failed, reason)
	return nil
}

func (w *world) Lock(locked site.Folder) error {
	if w.lockErr != nil {
		return w.lockErr
	}
	w.locks = append(w.locks, locked)
	return nil
}

func (w *world) Get(folderID string) []action.State {
	return w.actions[folderID]
}

func (w *world) Set(
	folderID string,
	items []action.State,
) error {
	w.actions[folderID] = items
	return nil
}

func (w *world) pushed(folderKey string) (ids []string) {
	for _, state := range w.actions[w.folders[folderKey].ID] {
		ids = append(ids, state.ID)
	}
	return ids
}

type checkouts struct {
	world *world
}

func (c checkouts) Create(
	repo string,
	path string,
	branch string,
	_ worktree.Parent,
) (
	added worktree.Added,
	err error,
) {
	if err = c.world.createErr[branch]; err != nil {
		return worktree.Added{}, err
	}
	c.world.created = append(c.world.created, created{repo: repo, path: path, branch: branch})
	return worktree.Added{}, nil
}

func (c checkouts) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added worktree.Added,
	err error,
) {
	if c.world.existingErr != nil {
		return worktree.Added{}, c.world.existingErr
	}
	c.world.existing = append(c.world.existing, created{repo: repo, path: path, branch: branch})
	return worktree.Added{}, nil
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

func (w *world) LocalTip(
	_ string,
	branch string,
) (
	sha string,
	err error,
) {
	return w.tips[branch], w.tipErr
}

func (w *world) Detach(dir string) error {
	if w.detachErr != nil {
		return w.detachErr
	}
	w.detached = append(w.detached, dir)
	return nil
}

func (w *world) RemoteBranches(
	_ string,
	protected []string,
	imported []string,
) (
	branches []worktree.RemoteBranch,
	err error,
) {
	if w.remoteErr != nil {
		return nil, w.remoteErr
	}
	for _, name := range w.remote {
		branches = append(branches, worktree.RemoteBranch{
			Name:      name,
			Protected: slices.Contains(protected, name),
			Imported:  slices.Contains(imported, name),
		})
	}
	return branches, nil
}

func (w *world) ProtectedBranches(_ string) []string {
	return w.protected
}

func (w *world) OpenPullRequests(_ string) []forge.PRLink {
	return w.links
}

func (w *world) DefaultBranch(_ string) string {
	return w.defaultName
}

func (w *world) Warn(message string) {
	w.warnings = append(w.warnings, message)
}

func (w *world) place(
	branch string,
	key string,
) {
	w.issued++
	w.folders[key] = folder.Stored{
		ID:   fmt.Sprintf("id-seed-%d", w.issued),
		Rev:  1,
		Spec: folder.Spec{Key: key, Style: folder.Style{Label: branch}},
	}
}

func (w *world) get(key string) folder.Stored {
	return w.folders[key]
}

func call(branchRow string) invocation.Call {
	return invocation.Call{SpaceID: space, SpaceRoot: spaceRoot, FolderKey: branchRow, PendingThreadID: pending}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func pathOf(branch string) string {
	return filepath.Join(spaceRoot, ".spaces", strings.ReplaceAll(branch, "/", "-")+".1")
}

func worktreeKey(branch string) string {
	return folder.WorktreeKey(repoPath, pathOf(branch))
}

func TestNewReturnsAServiceOverItsDeps(t *testing.T) {
	if newWorld().service() == nil {
		t.Fatal("service is nil")
	}
}

func expect[T comparable](
	t *testing.T,
	what string,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func expectDeep(
	t *testing.T,
	what string,
	got any,
	want any,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %+v, want %+v", what, got, want)
	}
}

func requireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) (message string) {
	t.Helper()
	var failure problem.Error
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v, want a %s error", err, kind)
	}
	expect(t, "error kind", failure.Kind, kind)
	return failure.Message
}
