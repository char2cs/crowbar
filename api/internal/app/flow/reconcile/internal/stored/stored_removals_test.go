package stored_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/step"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainowned "github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	spaceID  = "s1"
	gitOwner = "git"
)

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
) domaintree.Tree {
	return domaintree.Load(spaceID, folders, nil)
}

type storedFake struct {
	unfinished  []domainoperation.Operation
	tree        domaintree.Tree
	threads     map[string]agent.Thread
	runErr      error
	listErr     error
	treeErr     error
	beginErr    error
	finishErr   error
	failErr     error
	getErr      error
	deleteErr   error
	deleted     []string
	runs        []domainowned.Task
	finished    []string
	failed      map[string]error
	attemptKeys int
	startErr    error
	storeErr    error
	started     []fact.Spec
	stored      []fact.Intent
	replayed    bool
}

func (f *storedFake) Unfinished(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return f.unfinished, f.listErr
}

func (f *storedFake) BeginAttempt(
	_ context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	f.attemptKeys++
	return idempotency.AttemptKey(id, f.attemptKeys), f.beginErr
}

func (f *storedFake) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.finished = append(f.finished, id)
	return domainoperation.Operation{ID: id}, f.finishErr
}

func (f *storedFake) Refuse(
	_ context.Context,
	id string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	if f.failed == nil {
		f.failed = map[string]error{}
	}
	f.failed[id] = cause
	return domainoperation.Operation{ID: id}, f.failErr
}

func (f *storedFake) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.tree}, f.treeErr
}

func (f *storedFake) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	if f.getErr != nil {
		return agent.Thread{}, f.getErr
	}
	held, found := f.threads[id]
	if !found {
		return agent.Thread{}, problem.ErrNotFound
	}
	return held, nil
}

func (f *storedFake) Delete(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	f.deleted = append(f.deleted, id)
	return []string{id}, f.deleteErr
}

func (f *storedFake) Run(
	_ context.Context,
	run domainowned.Task,
) error {
	f.runs = append(f.runs, run)
	return f.runErr
}

func (f *storedFake) Start(
	_ context.Context,
	spec fact.Spec,
) (
	domainoperation.Operation,
	error,
) {
	f.started = append(f.started, spec)
	op := storedOperation(domainoperation.Running, spec.Subject.Folder)
	op.ID, op.Kind, op.Action, op.Attempt = spec.ID, spec.Kind, nil, 1
	if f.replayed {
		op.Action = &call.Action{ID: string(spec.Kind)}
	}
	return op, f.startErr
}

func (f *storedFake) Store(
	_ context.Context,
	_ string,
	intent fact.Intent,
) error {
	f.stored = append(f.stored, intent)
	return f.storeErr
}

func (f *storedFake) removals() stored.Removals {
	return stored.New(f, f, f, f, f, f, f, f, f)
}

func storedOperation(
	state domainoperation.State,
	folderID string,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:            "rm",
		Kind:          "repo.delete",
		Space:         spaceID,
		Folder:        folderID,
		State:         state,
		Origin:        event.UserOrigin(),
		Action:        &call.Action{ID: "git.discard-done", Target: folderID},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}
}

func withThread(
	held domainfolder.Folder,
	thread domainthread.ID,
) domainfolder.Folder {
	return domainfolder.Restore(held, held.Owner(), thread)
}

func TestStoredRemovalsRun(t *testing.T) {
	setup := withThread(ownedFolder(t, "wt", "/work/wt", domainfolder.Busy("create")), "t1")
	userFolder, err := domainfolder.New("mine", spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	userFolder.State = domainfolder.Busy("other")
	child := ownedFolder(t, "child", "/work/child", domainfolder.Busy("other"))
	child.Parent = "wt"
	elsewhere := ownedFolder(t, "elsewhere", "/work/elsewhere", domainfolder.Busy("other"))
	tests := []struct {
		name        string
		operation   domainoperation.Operation
		tree        domaintree.Tree
		threads     map[string]agent.Thread
		wantRuns    int
		wantDeleted []string
	}{
		{
			name:      "an idle target runs the stored action at once",
			operation: storedOperation(domainoperation.Accepted, "wt"),
			tree:      treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
			wantRuns:  1,
		},
		{
			name:      "a folder busy under its own operation does not hold it back",
			operation: storedOperation(domainoperation.Accepted, "wt"),
			tree:      treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Busy("rm"))),
			wantRuns:  1,
		},
		{
			name:        "a busy target loses its pending thread and the run waits for the lease",
			operation:   storedOperation(domainoperation.Accepted, "wt"),
			tree:        treeOf(setup),
			threads:     map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}},
			wantDeleted: []string{"t1"},
		},
		{
			name:      "a busy folder whose thread is no longer pending keeps it",
			operation: storedOperation(domainoperation.Accepted, "wt"),
			tree:      treeOf(setup),
			threads:   map[string]agent.Thread{"t1": {ID: "t1", State: "ready"}},
		},
		{
			name:      "a busy folder whose thread is gone has nothing to delete",
			operation: storedOperation(domainoperation.Accepted, "wt"),
			tree:      treeOf(setup),
		},
		{
			name:        "an owned folder under the target counts",
			operation:   storedOperation(domainoperation.Accepted, "wt"),
			tree:        treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()), withThread(child, "t2")),
			threads:     map[string]agent.Thread{"t2": {ID: "t2", State: "pending"}},
			wantDeleted: []string{"t2"},
		},
		{
			name:      "a folder outside the target and a user folder do not hold the run back",
			operation: storedOperation(domainoperation.Accepted, "wt"),
			tree:      treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()), elsewhere, userFolder),
			wantRuns:  1,
		},
		{
			name:        "a Space removal covers every owned folder of the Space",
			operation:   storedOperation(domainoperation.Accepted, ""),
			tree:        treeOf(withThread(elsewhere, "t3")),
			threads:     map[string]agent.Thread{"t3": {ID: "t3", State: "pending"}},
			wantDeleted: []string{"t3"},
		},
		{
			name:      "an operation already running is not started again",
			operation: storedOperation(domainoperation.Running, "wt"),
			tree:      treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
		},
		{
			name: "a thread's own create operation is not a removal",
			operation: func() domainoperation.Operation {
				op := storedOperation(domainoperation.Accepted, "wt")
				op.Kind = domainoperation.ThreadCreate
				return op
			}(),
			tree: treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
		},
		{
			name: "an operation without a stored action is not a removal",
			operation: func() domainoperation.Operation {
				op := storedOperation(domainoperation.Accepted, "wt")
				op.Action = nil
				return op
			}(),
			tree: treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &storedFake{unfinished: []domainoperation.Operation{tc.operation}, tree: tc.tree, threads: tc.threads}

			require.NoError(t, fake.removals().Run(t.Context()))

			assert.Len(t, fake.runs, tc.wantRuns)
			assert.Equal(t, tc.wantDeleted, fake.deleted)
			assert.Len(t, fake.finished, tc.wantRuns)
		})
	}
}

func TestStoredRemovalsRunUsesTheStoredOriginConsentAndAttempt(t *testing.T) {
	fake := &storedFake{
		unfinished: []domainoperation.Operation{storedOperation(domainoperation.Accepted, "wt")},
		tree:       treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
	}

	require.NoError(t, fake.removals().Run(t.Context()))

	require.Len(t, fake.runs, 1)
	assert.Equal(t, consent.DiscardWorkAtRisk, fake.runs[0].Consent)
	assert.Equal(t, idempotency.AttemptKey("rm", 1), fake.runs[0].Key)
	assert.Equal(t, event.UserOrigin(), fake.runs[0].Operation.Origin)
	assert.Equal(t, []string{"rm"}, fake.finished)
}

func TestStoredRemovalsResumeRunsLapsedOperationsWithTheResumeConsent(t *testing.T) {
	fake := &storedFake{
		unfinished: []domainoperation.Operation{
			storedOperation(domainoperation.Lapsed, "wt"),
			storedOperation(domainoperation.Accepted, "wt"),
		},
		tree: treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
	}

	require.NoError(t, fake.removals().Resume(t.Context()))

	require.Len(t, fake.runs, 1)
	assert.Equal(t, consent.KeepWorkAtRisk, fake.runs[0].Consent)
}

func TestStoredRemovalsRefusedRunStopsTheOperation(t *testing.T) {
	refused := problem.New(problem.Conflict, "work at risk")
	fake := &storedFake{
		unfinished: []domainoperation.Operation{storedOperation(domainoperation.Accepted, "wt")},
		tree:       treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
		runErr:     refused,
	}

	require.NoError(t, fake.removals().Run(t.Context()))

	assert.Equal(t, map[string]error{"rm": refused}, fake.failed)
	assert.Empty(t, fake.finished)
}

func TestStoredRemovalsRefusedSetupCancelStopsTheOperation(t *testing.T) {
	working := problem.New(problem.TreeSubtreeWorking, "a chat in here is still working")
	fake := &storedFake{
		unfinished: []domainoperation.Operation{storedOperation(domainoperation.Lapsed, "wt")},
		tree:       treeOf(withThread(ownedFolder(t, "wt", "/work/wt", domainfolder.Busy("create")), "t1")),
		threads:    map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}},
		deleteErr:  working,
	}

	require.NoError(t, fake.removals().Resume(t.Context()))

	require.ErrorIs(t, fake.failed["rm"], working)
	assert.Equal(t, 1, fake.attemptKeys)
	assert.Empty(t, fake.runs)
}

func TestStoredRemovalsReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	busy := withThread(ownedFolder(t, "wt", "/work/wt", domainfolder.Busy("create")), "t1")
	ready := treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()))
	pending := map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}}
	tests := []struct {
		name  string
		setup func(f *storedFake)
	}{
		{name: "listing operations", setup: func(f *storedFake) { f.listErr = boom }},
		{name: "reading the tree", setup: func(f *storedFake) { f.treeErr = boom }},
		{name: "reading a thread", setup: func(f *storedFake) { f.tree, f.getErr = treeOf(busy), boom }},
		{name: "deleting a thread", setup: func(f *storedFake) { f.tree, f.threads, f.deleteErr = treeOf(busy), pending, boom }},
		{name: "beginning the attempt", setup: func(f *storedFake) { f.tree, f.beginErr = ready, boom }},
		{name: "finishing", setup: func(f *storedFake) { f.tree, f.finishErr = ready, boom }},
		{name: "recording a refusal", setup: func(f *storedFake) { f.tree, f.runErr, f.failErr = ready, boom, boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &storedFake{unfinished: []domainoperation.Operation{storedOperation(domainoperation.Accepted, "wt")}}
			tc.setup(fake)

			assert.Error(t, fake.removals().Run(t.Context()))
		})
	}
}

func TestStoredRemovalsToleratesAThreadDeletedMeanwhile(t *testing.T) {
	fake := &storedFake{
		unfinished: []domainoperation.Operation{storedOperation(domainoperation.Accepted, "wt")},
		tree:       treeOf(withThread(ownedFolder(t, "wt", "/work/wt", domainfolder.Busy("create")), "t1")),
		threads:    map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}},
		deleteErr:  problem.ErrNotFound,
	}

	assert.NoError(t, fake.removals().Run(t.Context()))
}

type gatedStored struct {
	step.StoredRunner
	entered chan struct{}
	release chan struct{}
	active  atomic.Int32
	overlap atomic.Bool
}

func (g *gatedStored) Run(
	ctx context.Context,
	run domainowned.Task,
) error {
	if g.active.Add(1) > 1 {
		g.overlap.Store(true)
	}
	defer g.active.Add(-1)
	g.entered <- struct{}{}
	<-g.release
	return g.StoredRunner.Run(ctx, run)
}

func TestStoredRemovalsRunOneAttemptAtATime(t *testing.T) {
	fake := &storedFake{
		unfinished: []domainoperation.Operation{
			storedOperation(domainoperation.Accepted, "wt"),
			storedOperation(domainoperation.Lapsed, "wt"),
		},
		tree: treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
	}
	gate := &gatedStored{StoredRunner: fake, entered: make(chan struct{}, 2), release: make(chan struct{})}
	removals := stored.New(fake, fake, fake, fake, fake, fake, gate, fake, fake)
	var group sync.WaitGroup
	group.Go(func() { assert.NoError(t, removals.Run(t.Context())) })
	<-gate.entered
	group.Go(func() { assert.NoError(t, removals.Resume(t.Context())) })
	close(gate.release)
	group.Wait()

	assert.False(t, gate.overlap.Load())
	assert.Len(t, fake.runs, 2)
}

func holdRequest() call.HoldRequest {
	return call.HoldRequest{
		ID:            "rm",
		Action:        "git.discard",
		Space:         spaceID,
		Folder:        "wt",
		Values:        []byte(`{"x":1}`),
		Consent:       consent.KeepWorkAtRisk,
		ResumeConsent: consent.DiscardWorkAtRisk,
	}
}

func TestStoredRemovalsHold(t *testing.T) {
	busyTree := treeOf(withThread(ownedFolder(t, "wt", "/work/wt", domainfolder.Busy("create")), "t1"))
	readyTree := treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()))
	refused := problem.New(problem.Conflict, "work at risk")
	tests := []holdCase{
		{name: "an idle folder runs the action at once", tree: readyTree, wantRuns: 1, wantStored: 1},
		{
			name: "a refusal comes back and ends the operation", tree: readyTree, fake: storedFake{runErr: refused},
			wantErr: refused, wantRuns: 1, wantStored: 1, wantFailed: true,
		},
		{
			name: "a busy folder cancels its setup and refuses the removal", tree: busyTree,
			fake: storedFake{threads: map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}}}, wantStored: 1, wantDeleted: []string{"t1"},
			wantErr: errors.New("busy"), wantFailed: true,
		},
		{name: "a replayed id runs nothing again", tree: readyTree, fake: storedFake{replayed: true}},
		{name: "a start failure", tree: readyTree, fake: storedFake{startErr: errors.New("boom")}, wantErr: errors.New("boom")},
		{
			name: "an unstorable intent ends the operation", tree: readyTree, fake: storedFake{storeErr: errors.New("boom")},
			wantErr: errors.New("boom"), wantStored: 1, wantFailed: true,
		},
		{
			name: "an unreadable tree ends the operation", tree: readyTree, fake: storedFake{treeErr: errors.New("boom")},
			wantErr: errors.New("boom"), wantStored: 1, wantFailed: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type holdCase struct {
	name        string
	tree        domaintree.Tree
	fake        storedFake
	wantErr     error
	wantRuns    int
	wantStored  int
	wantDeleted []string
	wantFailed  bool
}

func (c holdCase) check(t *testing.T) {
	fake := c.fake
	fake.tree = c.tree

	err := fake.removals().Hold(t.Context(), holdRequest())

	assert.Len(t, fake.runs, c.wantRuns)
	assert.Len(t, fake.stored, c.wantStored)
	assert.Equal(t, c.wantDeleted, fake.deleted)
	assert.Equal(t, c.wantFailed, len(fake.failed) > 0)
	assert.Equal(t, c.wantRuns == 1 && !c.wantFailed, len(fake.finished) == 1)
	if c.wantErr != nil {
		require.ErrorContains(t, err, c.wantErr.Error())
		return
	}
	require.NoError(t, err)
}

func TestStoredRemovalsHoldStoresTheOwnerActionOnTheFolder(t *testing.T) {
	fake := &storedFake{tree: treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()))}

	require.NoError(t, fake.removals().Hold(t.Context(), holdRequest()))

	require.Len(t, fake.started, 1)
	assert.Equal(t, fact.Spec{
		ID:      "rm",
		Kind:    "git.discard",
		Label:   "git.discard",
		Subject: fact.Subject{Space: spaceID, Folder: "wt"},
		Origin:  event.UserOrigin(),
	}, fake.started[0])
	assert.Equal(t, fact.Intent{
		Origin:        event.UserOrigin(),
		Action:        &call.Action{ID: "git.discard", Target: "wt", Values: []byte(`{"x":1}`)},
		Consent:       consent.KeepWorkAtRisk,
		ResumeConsent: consent.DiscardWorkAtRisk,
	}, fake.stored[0])
	require.Len(t, fake.runs, 1)
	assert.Equal(t, idempotency.AttemptKey("rm", 1), fake.runs[0].Key)
	assert.Equal(t, consent.KeepWorkAtRisk, fake.runs[0].Consent)
}

func inner(
	folderID string,
	state string,
) domainoperation.Operation {
	return domainoperation.Operation{ID: "i", Space: spaceID, Folder: folderID, State: domainoperation.Running, RetryState: []byte(state)}
}

func TestStoredRemovalsResumePassesTheStateSavedInsideTheOperation(t *testing.T) {
	child := ownedFolder(t, "child", "/work/child", domainfolder.Ready())
	child.Parent = "wt"
	elsewhere := ownedFolder(t, "elsewhere", "/work/elsewhere", domainfolder.Ready())
	layout := treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()), child, elsewhere)
	tests := []struct {
		name  string
		state domainoperation.State
		inner []domainoperation.Operation
		want  string
	}{
		{name: "the state of an operation inside the run", state: domainoperation.Lapsed, inner: []domainoperation.Operation{inner("child", `{"checked":true}`)}, want: `{"checked":true}`},
		{name: "an operation outside the folder is not passed", state: domainoperation.Lapsed, inner: []domainoperation.Operation{inner("elsewhere", `{"checked":true}`)}},
		{name: "an operation without a saved state passes nothing", state: domainoperation.Lapsed, inner: []domainoperation.Operation{inner("child", "")}},
		{name: "a first run never gets it", state: domainoperation.Accepted, inner: []domainoperation.Operation{inner("child", `{"checked":true}`)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &storedFake{unfinished: append([]domainoperation.Operation{storedOperation(tc.state, "wt")}, tc.inner...), tree: layout}

			require.NoError(t, fake.removals().Resume(t.Context()))
			require.NoError(t, fake.removals().Run(t.Context()))

			require.Len(t, fake.runs, 1)
			assert.Equal(t, tc.want, string(fake.runs[0].State))
		})
	}
}

func TestStoredRemovalsSettleAnOperationThatAlreadyEnded(t *testing.T) {
	trap := errors.New("action crashed: unreachable")
	ended := fmt.Errorf("repository/operation: stale: %w", problem.ErrConflict)
	tests := []struct {
		name   string
		runErr error
		run    func(ctx context.Context, removals stored.Removals) error
		want   error
	}{
		{name: "a trapped sweep", runErr: trap, run: sweepRemovals},
		{name: "a finished sweep", run: sweepRemovals},
		{name: "a trapped held removal", runErr: trap, run: holdRemoval, want: trap},
		{name: "a finished held removal", run: holdRemoval},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &storedFake{
				unfinished: []domainoperation.Operation{storedOperation(domainoperation.Accepted, "wt")},
				tree:       treeOf(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())),
				runErr:     tt.runErr,
				failErr:    ended,
				finishErr:  ended,
			}

			err := tt.run(t.Context(), fake.removals())

			require.ErrorIs(t, err, tt.want)
			require.NotErrorIs(t, err, problem.ErrConflict)
		})
	}
}

func sweepRemovals(
	ctx context.Context,
	removals stored.Removals,
) error {
	return removals.Run(ctx)
}

func holdRemoval(
	ctx context.Context,
	removals stored.Removals,
) error {
	return removals.Hold(ctx, holdRequest())
}
