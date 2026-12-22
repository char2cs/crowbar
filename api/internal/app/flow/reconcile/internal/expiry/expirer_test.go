package expiry_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/expiry"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	opID         = "op1"
	lapseFactRaw = `{"reason":"timed out"}`
)

const spaceID = "s1"

type fakeBus struct {
	handler func(ctx context.Context, fact event.Fact) error
}

func (f *fakeBus) Follow(
	_ context.Context,
	_ string,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	f.handler = handler
	return nil
}

type rig struct {
	operations *fakeOperations
	folders    *fakeFolders
	threads    *fakeThreads
}

func newRig(
	t *testing.T,
	layout tree.Tree,
) rig {
	t.Helper()
	return rig{
		operations: &fakeOperations{},
		folders:    &fakeFolders{trees: map[string]tree.Tree{spaceID: layout}},
		threads:    &fakeThreads{held: map[string]agent.Thread{}},
	}
}

func (r rig) deliver(
	t *testing.T,
	fact event.Fact,
) error {
	t.Helper()
	bus := &fakeBus{}
	lapses := expiry.New(r.operations, r.folders, r.threads, r.threads)
	require.NoError(t, tracking.New(bus, lapses, nil, nil, nil, nil, nil).Start(t.Context()))
	return bus.handler(t.Context(), fact)
}

type fakeOperations struct {
	held   []domainoperation.Operation
	getErr error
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

type fakeFolders struct {
	trees     map[string]tree.Tree
	treeErr   error
	upsertErr error
	upserts   []folder.Upsert
}

func (f *fakeFolders) Tree(
	_ context.Context,
	id string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.trees[id]}, f.treeErr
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

func ownedFolder(
	t *testing.T,
	state domainfolder.State,
) domainfolder.Folder {
	t.Helper()
	owner := domainfolder.ExtensionOwner(extension.ID("git"))
	made, err := domainfolder.New("wt", spaceID, owner, "wt-key")
	require.NoError(t, err)
	made.Path = "/work/wt"
	made.State = state
	made.Rev = 3
	return made
}

func treeOf(
	folders ...domainfolder.Folder,
) tree.Tree {
	return tree.Load(spaceID, folders, nil)
}

func lapsedFact() event.Fact {
	return event.Fact{Name: event.OperationLapsed, Target: opID, Space: spaceID, Payload: []byte(lapseFactRaw)}
}

func lapsedOperation(
	state domainoperation.State,
) domainoperation.Operation {
	return domainoperation.Operation{ID: opID, Space: spaceID, Folder: "wt", Thread: "t1", State: state}
}

func TestLapse(t *testing.T) {
	busy := domainfolder.Busy(opID)
	pending := agent.Thread{ID: "t1", State: "pending"}
	tests := []struct {
		name        string
		operation   domainoperation.Operation
		folder      domainfolder.Folder
		thread      agent.Thread
		wantUpserts int
		wantThreads map[string]string
	}{
		{
			name:        "a lapsed lease fails its busy folder and its pending thread",
			operation:   lapsedOperation(domainoperation.Lapsed),
			folder:      ownedFolder(t, busy),
			thread:      pending,
			wantUpserts: 1,
			wantThreads: map[string]string{"t1": "timed out"},
		},
		{
			name:        "an operation naming its folder by owner key fails the folder busy under it",
			operation:   domainoperation.Operation{ID: opID, Space: spaceID, Folder: "wt-key", Thread: "t1", State: domainoperation.Lapsed},
			folder:      ownedFolder(t, busy),
			thread:      pending,
			wantUpserts: 1,
			wantThreads: map[string]string{"t1": "timed out"},
		},
		{
			name:        "an operation with no folder name fails the folder still busy under it",
			operation:   domainoperation.Operation{ID: opID, Space: spaceID, Thread: "t1", State: domainoperation.Lapsed},
			folder:      ownedFolder(t, busy),
			thread:      pending,
			wantUpserts: 1,
			wantThreads: map[string]string{"t1": "timed out"},
		},
		{
			name:        "a ready thread is left alone",
			operation:   lapsedOperation(domainoperation.Lapsed),
			folder:      ownedFolder(t, busy),
			thread:      agent.Thread{ID: "t1", State: "ready"},
			wantUpserts: 1,
		},
		{
			name:        "a folder busy under a newer operation is not failed",
			operation:   lapsedOperation(domainoperation.Lapsed),
			folder:      ownedFolder(t, domainfolder.Busy("op2")),
			thread:      pending,
			wantThreads: map[string]string{"t1": "timed out"},
		},
		{
			name:      "an operation retried since the lapse is a stale event",
			operation: lapsedOperation(domainoperation.Running),
			folder:    ownedFolder(t, busy),
			thread:    pending,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf(tc.folder))
			r.operations.held = []domainoperation.Operation{tc.operation}
			r.threads.held["t1"] = tc.thread

			require.NoError(t, r.deliver(t, lapsedFact()))

			assert.Len(t, r.folders.upserts, tc.wantUpserts)
			assert.Equal(t, tc.wantThreads, r.threads.failed)
		})
	}
}

func TestLapseKeepsTheFolderAsItWasAndFailsItsState(t *testing.T) {
	r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
	r.operations.held = []domainoperation.Operation{lapsedOperation(domainoperation.Lapsed)}

	require.NoError(t, r.deliver(t, lapsedFact()))

	require.Len(t, r.folders.upserts, 1)
	got := r.folders.upserts[0]
	assert.Equal(t, domainfolder.State{Kind: domainfolder.StateFailed, Operation: opID, Reason: "timed out"}, got.Spec.State)
	assert.Equal(t, "/work/wt", got.Spec.Path)
	assert.Equal(t, uint64(3), got.ExpectedRev)
	assert.Equal(t, "wt-key", got.Key)
}

func TestLapseWithoutTargets(t *testing.T) {
	r := newRig(t, treeOf())
	r.operations.held = []domainoperation.Operation{{ID: opID, Space: spaceID, State: domainoperation.Lapsed}}

	require.NoError(t, r.deliver(t, lapsedFact()))

	assert.Empty(t, r.folders.upserts)
	assert.Empty(t, r.threads.failed)
}

func TestLapseIgnoresWhatIsGone(t *testing.T) {
	tests := []struct {
		name  string
		setup func(r *rig)
	}{
		{name: "unknown operation", setup: func(r *rig) { r.operations.held = nil }},
		{name: "folder already deleted", setup: func(r *rig) { r.folders.trees[spaceID] = treeOf() }},
		{name: "thread already deleted", setup: func(r *rig) { delete(r.threads.held, "t1") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
			r.operations.held = []domainoperation.Operation{lapsedOperation(domainoperation.Lapsed)}
			r.threads.held["t1"] = agent.Thread{ID: "t1", State: "pending"}
			tc.setup(&r)

			assert.NoError(t, r.deliver(t, lapsedFact()))
		})
	}
}

func TestLapseReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		fact  event.Fact
		setup func(r *rig)
	}{
		{name: "bad payload", fact: event.Fact{Name: event.OperationLapsed, Target: opID, Payload: []byte("{")}, setup: func(*rig) {}},
		{name: "operation read", fact: lapsedFact(), setup: func(r *rig) { r.operations.getErr = boom }},
		{name: "tree read", fact: lapsedFact(), setup: func(r *rig) { r.folders.treeErr = boom }},
		{name: "folder write", fact: lapsedFact(), setup: func(r *rig) { r.folders.upsertErr = boom }},
		{name: "thread read", fact: lapsedFact(), setup: func(r *rig) { r.threads.getErr = boom }},
		{name: "thread write", fact: lapsedFact(), setup: func(r *rig) { r.threads.failErr = boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
			r.operations.held = []domainoperation.Operation{lapsedOperation(domainoperation.Lapsed)}
			r.threads.held["t1"] = agent.Thread{ID: "t1", State: "pending"}
			tc.setup(&r)

			assert.Error(t, r.deliver(t, tc.fact))
		})
	}
}
