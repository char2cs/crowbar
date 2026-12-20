package branchimport_test

import (
	"fmt"
	"path/filepath"
	"slices"

	action "github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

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
	folders         map[string]store.Entry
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
	holders         map[string]checkout.Holder
	tips            map[string]string
	tipErr          error
	detached        []string
	detachErr       error
	remote          []string
	remoteErr       error
	protected       []string
	links           []pull.PRLink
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
		folders:     map[string]store.Entry{repoKey: {ID: "id-repo", Rev: 1, Spec: record.Spec{Key: repoKey}}},
		createErr:   map[string]error{},
		holders:     map[string]checkout.Holder{},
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
	listed []store.Entry,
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
	spec record.Spec,
	rev uint64,
) (
	stored store.Entry,
	err error,
) {
	current, found := w.folders[spec.Key]
	if rev != 0 && rev != current.Rev {
		return store.Entry{}, fmt.Errorf("stale revision %d for %s", rev, spec.Key)
	}
	if w.upsertFailAt[string(spec.State.Phase)] {
		return store.Entry{}, errBoom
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
	operation work.Operation,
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
	_ checkout.Parent,
) (
	added checkout.Added,
	err error,
) {
	if err = c.world.createErr[branch]; err != nil {
		return checkout.Added{}, err
	}
	c.world.created = append(c.world.created, created{repo: repo, path: path, branch: branch})
	return checkout.Added{}, nil
}

func (c checkouts) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added checkout.Added,
	err error,
) {
	if c.world.existingErr != nil {
		return checkout.Added{}, c.world.existingErr
	}
	c.world.existing = append(c.world.existing, created{repo: repo, path: path, branch: branch})
	return checkout.Added{}, nil
}

func (w *world) ResolveHolder(
	_ string,
	branch string,
) (
	holder checkout.Holder,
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
	branches []checkout.RemoteBranch,
	err error,
) {
	if w.remoteErr != nil {
		return nil, w.remoteErr
	}
	for _, name := range w.remote {
		branches = append(branches, checkout.RemoteBranch{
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

func (w *world) OpenPullRequests(_ string) []pull.PRLink {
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
	w.folders[key] = store.Entry{
		ID:   fmt.Sprintf("id-seed-%d", w.issued),
		Rev:  1,
		Spec: record.Spec{Key: key, Style: record.Style{Label: branch}},
	}
}

func (w *world) get(key string) store.Entry {
	return w.folders[key]
}
