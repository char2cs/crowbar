package expiry_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/expiry"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking/port"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const opID = "op1"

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
	spacesErr  error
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

func (r rig) expiry() port.LapseExpiry {
	return expiry.New(r.operations, r.folders, r.threads, r, r.threads)
}

func (r rig) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: spaceID}}, r.spacesErr
}

func (r rig) deliver(
	t *testing.T,
	fact event.Fact,
) error {
	t.Helper()
	bus := &fakeBus{}
	lapses := r.expiry()
	require.NoError(t, tracking.New(bus, lapses, nil, nil, nil, nil, nil).Start(t.Context()))
	return bus.handler(t.Context(), fact)
}

type fakeOperations struct {
	held    []domainoperation.Operation
	getErr  error
	holding bool
}

func (f *fakeOperations) Settle(
	_ context.Context,
	id string,
	act func(domainoperation.Operation) error,
) error {
	if f.getErr != nil {
		return f.getErr
	}
	for _, op := range f.held {
		if op.ID != id {
			continue
		}
		f.holding = true
		defer func() { f.holding = false }()
		return act(op)
	}
	return nil
}

func (f *fakeOperations) beginAttempt() bool {
	if f.holding {
		return false
	}
	for i := range f.held {
		f.held[i].State = domainoperation.Running
	}
	return true
}

type fakeFolders struct {
	trees     map[string]tree.Tree
	onTree    func()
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
	if f.onTree != nil {
		f.onTree()
	}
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
	return event.Fact{Name: event.OperationLapsed, Target: opID, Space: spaceID}
}

func lapsedOperation(
	state domainoperation.State,
) domainoperation.Operation {
	return domainoperation.Operation{ID: opID, Kind: domainoperation.ThreadCreate, Space: spaceID, Folder: "wt", Thread: "t1", State: state, Error: stoppedBy("timed out")}
}

func stoppedBy(
	reason string,
) *problem.Problem {
	failure := problem.Of(problem.New(problem.Conflict, reason))
	return &failure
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
			operation:   domainoperation.Operation{ID: opID, Kind: domainoperation.ThreadCreate, Space: spaceID, Folder: "wt-key", Thread: "t1", State: domainoperation.Lapsed, Error: stoppedBy("timed out")},
			folder:      ownedFolder(t, busy),
			thread:      pending,
			wantUpserts: 1,
			wantThreads: map[string]string{"t1": "timed out"},
		},
		{
			name:        "an operation with no folder name fails the folder still busy under it",
			operation:   domainoperation.Operation{ID: opID, Kind: domainoperation.ThreadCreate, Space: spaceID, Thread: "t1", State: domainoperation.Lapsed, Error: stoppedBy("timed out")},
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
	r.operations.held = []domainoperation.Operation{{ID: opID, Space: spaceID, State: domainoperation.Lapsed, Error: stoppedBy("timed out")}}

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

const changedReason = "the folder changed"

func failedOperation(
	state domainoperation.State,
) domainoperation.Operation {
	return domainoperation.Operation{ID: opID, Kind: domainoperation.ThreadCreate, Space: spaceID, Thread: "t1", State: state, Error: stoppedBy(changedReason)}
}

func changedFact() event.Fact {
	return event.Fact{Name: event.OperationChanged, Target: opID, Space: spaceID}
}

func treeWaiting(
	t *testing.T,
	held domainfolder.Folder,
) tree.Tree {
	t.Helper()
	return tree.Load(spaceID, []domainfolder.Folder{held}, map[thread.ID]domainfolder.Placement{"t1": {Folder: held.ID}})
}

type settledCase struct {
	name        string
	operation   domainoperation.Operation
	layout      tree.Tree
	thread      string
	wantUpserts int
	wantThreads map[string]string
}

func settledCases(
	t *testing.T,
) []settledCase {
	t.Helper()
	failed := failedOperation(domainoperation.Failed)
	busy := ownedFolder(t, domainfolder.Busy(opID))
	made := domainfolder.Restore(busy, busy.Owner(), "t1")
	waiting := map[string]string{"t1": changedReason}
	ready := ownedFolder(t, domainfolder.Ready())
	broken := ownedFolder(t, domainfolder.State{Kind: domainfolder.StateFailed, Operation: opID, Reason: "git failed"})
	newer := ownedFolder(t, domainfolder.Busy("op2"))
	return []settledCase{
		{name: "a busy folder fails and a thread elsewhere is left", operation: failed, layout: treeOf(busy), thread: "pending", wantUpserts: 1},
		{name: "a pending thread placed in the folder fails", operation: failed, layout: treeWaiting(t, busy), thread: "pending", wantUpserts: 1, wantThreads: waiting},
		{name: "a pending thread the folder was made for fails", operation: failed, layout: treeOf(made), thread: "pending", wantUpserts: 1, wantThreads: waiting},
		{name: "a ready thread in the folder is left", operation: failed, layout: treeWaiting(t, busy), thread: "ready", wantUpserts: 1},
		{name: "a ready folder is not touched", operation: failed, layout: treeWaiting(t, ready), thread: "pending"},
		{name: "a folder failed already is not touched", operation: failed, layout: treeWaiting(t, broken), thread: "pending"},
		{name: "a folder busy on another operation is not touched", operation: failed, layout: treeWaiting(t, newer), thread: "pending"},
		{name: "a cancelled operation changes nothing", operation: failedOperation(domainoperation.Cancelled), layout: treeWaiting(t, busy), thread: "pending"},
		{name: "a succeeded operation changes nothing", operation: failedOperation(domainoperation.Succeeded), layout: treeWaiting(t, busy), thread: "pending"},
	}
}

func (c settledCase) rig(
	t *testing.T,
) rig {
	t.Helper()
	r := newRig(t, c.layout)
	r.operations.held = []domainoperation.Operation{c.operation}
	r.threads.held["t1"] = agent.Thread{ID: "t1", State: c.thread}
	return r
}

func (c settledCase) assert(
	t *testing.T,
	r rig,
) {
	t.Helper()
	require.Len(t, r.folders.upserts, c.wantUpserts)
	assert.Equal(t, c.wantThreads, r.threads.failed)
	for _, got := range r.folders.upserts {
		want := domainfolder.State{Kind: domainfolder.StateFailed, Operation: opID, Reason: changedReason}
		assert.Equal(t, want, got.Spec.State)
	}
}

func TestEndedOperationSettlesItsFolders(t *testing.T) {
	for _, tc := range settledCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.rig(t)

			require.NoError(t, r.deliver(t, changedFact()))

			tc.assert(t, r)
		})
	}
}

func TestSweepSettlesWhatFailedBeforeTheBoot(t *testing.T) {
	for _, tc := range settledCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.rig(t)

			require.NoError(t, r.expiry().Sweep(t.Context()))

			tc.assert(t, r)
		})
	}
}

func TestSweepLeavesALapsedOperationToItsFact(t *testing.T) {
	r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
	r.operations.held = []domainoperation.Operation{lapsedOperation(domainoperation.Lapsed)}

	require.NoError(t, r.expiry().Sweep(t.Context()))

	assert.Empty(t, r.folders.upserts)
}

func TestSweepReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		setup func(r *rig)
	}{
		{name: "space list", setup: func(r *rig) { r.spacesErr = boom }},
		{name: "tree read", setup: func(r *rig) { r.folders.treeErr = boom }},
		{name: "operation read", setup: func(r *rig) { r.operations.getErr = boom }},
		{name: "folder write", setup: func(r *rig) { r.folders.upsertErr = boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
			r.operations.held = []domainoperation.Operation{failedOperation(domainoperation.Failed)}
			tc.setup(&r)

			assert.ErrorIs(t, r.expiry().Sweep(t.Context()), boom)
		})
	}
}

func TestAThreadThatCannotFailLeavesItsFolderBusyForTheNextDelivery(t *testing.T) {
	boom := errors.New("boom")
	r := newRig(t, treeWaiting(t, ownedFolder(t, domainfolder.Busy(opID))))
	r.operations.held = []domainoperation.Operation{failedOperation(domainoperation.Failed)}
	r.threads.held["t1"] = agent.Thread{ID: "t1", State: "pending"}
	r.threads.failErr = boom

	require.ErrorIs(t, r.deliver(t, changedFact()), boom)

	assert.Empty(t, r.folders.upserts)
}

func TestARefusedFolderWriteIsAppliedOnTheNextDelivery(t *testing.T) {
	r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
	r.operations.held = []domainoperation.Operation{failedOperation(domainoperation.Failed)}
	r.folders.upsertErr = storage.Conflict{Revision: 4}
	require.ErrorIs(t, r.deliver(t, changedFact()), storage.ErrConflict)
	moved := ownedFolder(t, domainfolder.Busy(opID))
	moved.Rev = 4
	r.folders.trees[spaceID] = treeOf(moved)
	r.folders.upsertErr = nil

	require.NoError(t, r.deliver(t, changedFact()))

	require.Len(t, r.folders.upserts, 2)
	assert.Equal(t, uint64(4), r.folders.upserts[1].ExpectedRev)
}

func TestALapsedThreadThatCannotFailStillFailsItsFolder(t *testing.T) {
	boom := errors.New("boom")
	r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
	r.operations.held = []domainoperation.Operation{lapsedOperation(domainoperation.Lapsed)}
	r.threads.held["t1"] = agent.Thread{ID: "t1", State: "pending"}
	r.threads.failErr = boom

	require.ErrorIs(t, r.deliver(t, lapsedFact()), boom)

	assert.Len(t, r.folders.upserts, 1)
}

func reasonsOf(
	upserts []folder.Upsert,
) (
	reasons []string,
) {
	for _, got := range upserts {
		reasons = append(reasons, got.Spec.State.Reason)
	}
	return reasons
}

func TestAFailedOperationWithoutAReasonSettlesAsInterrupted(t *testing.T) {
	bare := domainoperation.Operation{ID: opID, Kind: domainoperation.ThreadCreate, Space: spaceID, State: domainoperation.Failed}
	tests := []struct {
		name   string
		layout tree.Tree
		want   []string
	}{
		{name: "no folder waits on it", layout: treeOf()},
		{name: "a folder is busy on it", layout: treeOf(ownedFolder(t, domainfolder.Busy(opID))), want: []string{"Crowbar restarted"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.layout)
			r.operations.held = []domainoperation.Operation{bare}

			require.NoError(t, r.deliver(t, changedFact()))

			assert.Equal(t, tc.want, reasonsOf(r.folders.upserts))
		})
	}
}

func TestNoNewAttemptStartsWhileAStoppedOneIsSettled(t *testing.T) {
	for _, state := range []domainoperation.State{domainoperation.Failed, domainoperation.Lapsed} {
		t.Run(string(state), func(t *testing.T) { assertSettledBeforeTheRetry(t, state) })
	}
}

func assertSettledBeforeTheRetry(
	t *testing.T,
	state domainoperation.State,
) {
	t.Helper()
	r := newRig(t, treeOf(ownedFolder(t, domainfolder.Busy(opID))))
	r.operations.held = []domainoperation.Operation{lapsedOperation(state)}
	r.threads.held["t1"] = agent.Thread{ID: "t1", State: "pending"}
	began := false
	r.folders.onTree = func() { began = r.operations.beginAttempt() || began }

	require.NoError(t, r.deliver(t, lapsedFact()))

	assert.False(t, began, "a retry began between the read of the operation and the writes")
	assert.True(t, r.operations.beginAttempt())
}

func TestAnotherOperationStoppedBeforeTheRetryDoesNotFailTheRevivedThread(t *testing.T) {
	for _, state := range []domainoperation.State{domainoperation.Failed, domainoperation.Lapsed} {
		t.Run(string(state), func(t *testing.T) { assertRevivedThreadSurvives(t, state) })
	}
}

func assertRevivedThreadSurvives(
	t *testing.T,
	state domainoperation.State,
) {
	t.Helper()
	r := newRig(t, treeOf())
	other := lapsedOperation(state)
	other.Kind = domainoperation.Kind("git.worktree-add")
	r.operations.held = []domainoperation.Operation{other}
	r.threads.held["t1"] = agent.Thread{ID: "t1", State: "pending"}

	require.NoError(t, r.deliver(t, lapsedFact()))

	assert.Empty(t, r.threads.failed)
}
