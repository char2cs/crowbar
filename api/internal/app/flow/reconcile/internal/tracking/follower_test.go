package tracking_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/expiry"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	spaceID  = "s1"
	gitOwner = "git"
)

type fakeBus struct {
	handler func(ctx context.Context, fact event.Fact) error
	err     error
}

func (f *fakeBus) Follow(
	_ context.Context,
	_ string,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	f.handler = handler
	return f.err
}

type fakeSpaces struct {
	ids []string
	err error
}

func (f fakeSpaces) List(
	context.Context,
) (
	held []space.Space,
	err error,
) {
	for _, id := range f.ids {
		held = append(held, space.Space{ID: id})
	}
	return held, f.err
}

type fakeOperations struct {
	held        []domainoperation.Operation
	getErr      error
	snapshotErr error
	cancelErr   map[string]error
	cancelled   []string
	reopened    []string
}

func (f *fakeOperations) BeginAttempt(
	_ context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	f.reopened = append(f.reopened, id)
	return idempotency.AttemptKey(id, 2), nil
}

func (f *fakeOperations) Get(
	_ context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	for _, op := range f.held {
		if op.ID == id {
			return &op, f.getErr
		}
	}
	return nil, f.getErr
}

func (f *fakeOperations) OpenOfThread(
	_ context.Context,
	threadID string,
) (
	open []domainoperation.Operation,
	err error,
) {
	for _, op := range f.held {
		if op.Thread.String() == threadID && op.State.Open() {
			open = append(open, op)
		}
	}
	return open, f.snapshotErr
}

func (f *fakeOperations) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.cancelled = append(f.cancelled, id)
	return domainoperation.Operation{ID: id}, f.cancelErr[id]
}

type fakeFolders struct {
	trees     map[string]tree.Tree
	treeErr   error
	upsertErr error
	detachErr error
	dropErr   error
	upserts   []folder.Upsert
	detached  []string
	dropped   []thread.ID
	removed   []domainfolder.Key
}

func (f *fakeFolders) Remove(
	_ context.Context,
	_ extension.ID,
	_ string,
	key domainfolder.Key,
) error {
	f.removed = append(f.removed, key)
	return nil
}

func (f *fakeFolders) Drop(
	_ context.Context,
	_ string,
	id thread.ID,
	_ threadview.Working,
) error {
	f.dropped = append(f.dropped, id)
	return f.dropErr
}

func (f *fakeFolders) Tree(
	_ context.Context,
	spaceID string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.trees[spaceID]}, f.treeErr
}

func (f *fakeFolders) Upsert(
	_ context.Context,
	cmd folder.Upsert,
) (
	tree.Tree,
	error,
) {
	f.upserts = append(f.upserts, cmd)
	return tree.Tree{}, f.upsertErr
}

func (f *fakeFolders) Detach(
	_ context.Context,
	_ string,
	id string,
) (
	tree.Tree,
	error,
) {
	f.detached = append(f.detached, id)
	return tree.Tree{}, f.detachErr
}

type fakeThreads struct {
	held    map[string]agent.Thread
	getErr  error
	failErr error
	failed  map[string]string
}

func (f *fakeThreads) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	if f.getErr != nil {
		return agent.Thread{}, f.getErr
	}
	held, found := f.held[id]
	if !found {
		return agent.Thread{}, problem.ErrNotFound
	}
	return held, nil
}

func (f *fakeThreads) Fail(
	_ context.Context,
	id string,
	reason string,
) (
	agent.Thread,
	error,
) {
	if f.failed == nil {
		f.failed = map[string]string{}
	}
	f.failed[id] = reason
	return agent.Thread{ID: id}, f.failErr
}

func (f *fakeThreads) IsWorking(
	_ thread.ID,
) bool {
	return false
}

type fakePaths struct {
	present map[string]bool
	err     error
}

func (f *fakePaths) Exists(
	path string,
) (
	bool,
	error,
) {
	return f.present[path], f.err
}

type fakeDecorations struct {
	deleted   []string
	closed    []string
	deleteErr error
	closeErr  error
	forgotten []string
	forgetErr error
}

func (f *fakeDecorations) DeleteTarget(
	_ context.Context,
	spaceID string,
	kind string,
	id string,
) error {
	f.deleted = append(f.deleted, spaceID+"/"+kind+"/"+id)
	return f.deleteErr
}

func (f *fakeDecorations) CloseSpace(
	_ context.Context,
	spaceID string,
) error {
	f.closed = append(f.closed, spaceID)
	return f.closeErr
}

func (f *fakeDecorations) ForgetSpace(
	_ context.Context,
	spaceID string,
) error {
	f.forgotten = append(f.forgotten, spaceID)
	return f.forgetErr
}

type fakeTerminals struct {
	held    map[string][]domainterminal.FolderSession
	killErr error
	killed  []string
}

func (f *fakeTerminals) SessionsOfFolder(
	folderID string,
) []domainterminal.FolderSession {
	return f.held[folderID]
}

func (f *fakeTerminals) Kill(
	_ context.Context,
	sessionID string,
) error {
	f.killed = append(f.killed, sessionID)
	return f.killErr
}

type detachmentFake struct {
	fakeSpaces
	*fakeFolders
	*fakePaths
}

type deletionFake struct {
	*fakeOperations
	*fakeFolders
	*fakePaths
}

type rig struct {
	bus         *fakeBus
	operations  *fakeOperations
	folders     *fakeFolders
	threads     *fakeThreads
	paths       *fakePaths
	decorations *fakeDecorations
	terminals   *fakeTerminals
	flow        tracking.Reconcile
}

func newRig(
	t *testing.T,
	layout tree.Tree,
) (
	r rig,
) {
	t.Helper()
	r = rig{
		bus:         &fakeBus{},
		operations:  &fakeOperations{},
		folders:     &fakeFolders{trees: map[string]tree.Tree{spaceID: layout}},
		threads:     &fakeThreads{held: map[string]agent.Thread{}},
		paths:       &fakePaths{present: map[string]bool{}},
		decorations: &fakeDecorations{},
		terminals:   &fakeTerminals{held: map[string][]domainterminal.FolderSession{}},
	}
	r.flow = tracking.New(
		r.bus,
		expiry.New(r.operations, r.folders, r.threads, fakeSpaces{ids: []string{spaceID}}, r.threads),
		detachmentFake{fakeSpaces: fakeSpaces{ids: []string{spaceID}}, fakeFolders: r.folders, fakePaths: r.paths},
		deletionFake{fakeOperations: r.operations, fakeFolders: r.folders, fakePaths: r.paths},
		r.decorations,
		r.terminals,
		r.threads,
	)
	require.NoError(t, r.flow.Start(t.Context()))
	return r
}

func (r rig) deliver(
	t *testing.T,
	fact event.Fact,
) error {
	t.Helper()
	return r.bus.handler(t.Context(), fact)
}

func ownedFolder(
	t *testing.T,
	id string,
	path string,
	state domainfolder.State,
) domainfolder.Folder {
	t.Helper()
	owner := domainfolder.ExtensionOwner(extension.ID(gitOwner))
	made, err := domainfolder.New(id, spaceID, owner, id+"-key")
	require.NoError(t, err)
	made.Path = path
	made.State = state
	made.Rev = 3
	return made
}

func treeOf(
	folders ...domainfolder.Folder,
) tree.Tree {
	return tree.Load(spaceID, folders, nil)
}

func TestStart(t *testing.T) {
	tests := []struct {
		name    string
		busErr  error
		wantErr bool
	}{
		{name: "subscribes to the bus"},
		{name: "a refused subscription is reported", busErr: errors.New("closed"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bus := &fakeBus{err: tc.busErr}
			flow := tracking.New(bus, nil, nil, nil, nil, nil, nil)

			err := flow.Start(t.Context())

			assert.Equal(t, tc.wantErr, err != nil)
			assert.NotNil(t, bus.handler)
		})
	}
}

func TestUnrelatedFactsTouchNothing(t *testing.T) {
	r := newRig(t, treeOf())

	require.NoError(t, r.deliver(t, event.Fact{Name: event.ThreadCreated, Target: "t1", Space: spaceID}))

	assert.Empty(t, r.operations.cancelled)
	assert.Empty(t, r.decorations.deleted)
	assert.Empty(t, r.folders.detached)
}

func (f *fakeOperations) Settle(
	ctx context.Context,
	id string,
	act func(domainoperation.Operation) error,
) error {
	op, err := f.Get(ctx, id)
	if err != nil || op == nil {
		return err
	}
	return act(*op)
}
