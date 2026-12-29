package launch_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/launch"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	repoFolder   = "repo-folder"
	otherFolder  = "other-folder"
	otherThread  = "other-thread"
	failedReason = "git failed"
)

type startRig struct {
	log         []string
	operations  []domainoperation.Operation
	tree        tree.Tree
	failures    []string
	treeErr     error
	snapshotErr error
	progressErr error
	startErr    error
	startState  string
	finishErr   error
	failErr     error
}

func (r *startRig) Folder(
	_ context.Context,
	_ string,
	id string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	held, found := r.tree.Folder(id)
	return held, found, r.treeErr
}

func (r *startRig) PlacedFolder(
	_ context.Context,
	subject thread.ID,
) (
	string,
	bool,
	error,
) {
	at, placed := r.tree.Placement(subject)
	return at.Folder, placed, r.treeErr
}

func (r *startRig) Open(
	_ context.Context,
	kind domainoperation.Kind,
	space string,
) (
	open []domainoperation.Operation,
	err error,
) {
	for _, op := range r.operations {
		mine := op.Kind == kind && op.Space == space
		if mine && op.State.Open() {
			open = append(open, op)
		}
	}
	return open, r.snapshotErr
}

func (r *startRig) Get(
	_ context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	for _, op := range r.operations {
		if op.ID == id {
			return &op, nil
		}
	}
	return nil, r.snapshotErr
}

func (r *startRig) Progress(
	_ context.Context,
	id string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	r.log = append(r.log, "progress:"+id+":"+item.ID)
	return domainoperation.Operation{}, r.progressErr
}

func (r *startRig) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	r.log = append(r.log, "finish:"+id)
	return domainoperation.Operation{}, r.finishErr
}

func (r *startRig) Start(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	r.log = append(r.log, "start:"+id)
	return agent.Thread{ID: id, State: r.startState}, r.startErr
}

func (r *startRig) Run(
	_ context.Context,
	id string,
	_ int,
	cause error,
) error {
	r.log = append(r.log, "fail:"+id)
	r.failures = append(r.failures, problem.Of(cause).Message)
	return r.failErr
}

func startTree(
	t *testing.T,
	state domainfolder.State,
) (
	layout tree.Tree,
) {
	t.Helper()
	layout = insertFolder(t, tree.Empty(spaceID), ownedFolder(t, repoFolder, "", "repo-key", state), 0)
	layout = insertFolder(t, layout, ownedFolder(t, otherFolder, "", "other-key", domainfolder.Ready()), 1)
	layout, err := layout.InsertThread(threadID, domainfolder.Placement{Folder: repoFolder}, 0)
	require.NoError(t, err)
	layout, err = layout.InsertThread(otherThread, domainfolder.Placement{Folder: otherFolder}, 1)
	require.NoError(t, err)
	return layout
}

func submittedItems() []domainoperation.Item {
	return []domainoperation.Item{{ID: "newthread/submits", State: domainoperation.Succeeded}}
}

type startRunCase struct {
	name        string
	state       domainfolder.State
	folder      string
	configure   func(*startRig)
	wantLog     []string
	wantStarted bool
	wantReason  string
	wantErr     error
}

func TestStartRun(t *testing.T) {
	t.Parallel()
	progress := "progress:" + threadID + ":newthread/submits"
	tests := []startRunCase{
		{name: "a ready folder starts the thread and completes the operation", state: domainfolder.Ready(), folder: repoFolder, wantLog: []string{progress, "start:" + threadID, "finish:" + threadID}, wantStarted: true},
		{name: "the top of a space has no folder to wait for", state: domainfolder.Busy("op"), folder: "", wantLog: []string{progress, "start:" + threadID, "finish:" + threadID}, wantStarted: true},
		{name: "a busy folder waits and leaves the operation open", state: domainfolder.Busy("op"), folder: repoFolder, wantLog: []string{progress}},
		{name: "a failed folder is an error carrying its reason", state: domainfolder.Failed(failedReason), folder: repoFolder, wantLog: []string{progress}, wantReason: failedReason},
		{name: "an operation already settled by a racing start is not an error", state: domainfolder.Ready(), folder: repoFolder, configure: func(r *startRig) { r.finishErr = problem.ErrConflict }, wantLog: []string{progress, "start:" + threadID, "finish:" + threadID}, wantStarted: true},
		{name: "a folder that is not in the layout is refused", state: domainfolder.Ready(), folder: "missing", wantLog: []string{progress}, wantErr: request.ErrUnknownFolder},
		{name: "submits that cannot be recorded stop the start", state: domainfolder.Ready(), folder: repoFolder, configure: func(r *startRig) { r.progressErr = errStore }, wantLog: []string{progress}, wantErr: errStore},
		{name: "an unreadable layout stops the start", state: domainfolder.Ready(), folder: repoFolder, configure: func(r *startRig) { r.treeErr = errStore }, wantLog: []string{progress}, wantErr: errStore},
		{name: "a thread that cannot start leaves the operation open", state: domainfolder.Ready(), folder: repoFolder, configure: func(r *startRig) { r.startErr = errStore }, wantLog: []string{progress, "start:" + threadID}, wantErr: errStore},
		{name: "a thread whose first prompt is not delivered is left to the caller to fail", state: domainfolder.Ready(), folder: repoFolder, configure: func(r *startRig) { r.startState, r.startErr = "failed", errStore }, wantLog: []string{progress, "start:" + threadID}, wantErr: errStore},
		{name: "an operation that cannot finish is an error", state: domainfolder.Ready(), folder: repoFolder, configure: func(r *startRig) { r.finishErr = errStore }, wantLog: []string{progress, "start:" + threadID, "finish:" + threadID}, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c startRunCase) check(t *testing.T) {
	t.Parallel()
	rig := &startRig{tree: startTree(t, c.state)}
	if c.configure != nil {
		c.configure(rig)
	}
	start := launch.New(rig, rig, rig, rig, rig, rig, everyAttempt{})
	started, err := start.Run(context.Background(), input.Launch{Space: spaceID, Thread: threadID, Folder: c.folder})
	assert.Equal(t, c.wantLog, rig.log)
	assert.Equal(t, c.wantStarted, started)
	assert.Empty(t, rig.failures)
	if c.wantReason != "" {
		assert.Equal(t, problem.Conflict, problem.CodeOf(err))
		assert.Equal(t, c.wantReason, problem.Of(err).Message)
		return
	}
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
}

func awaiting(
	id string,
	mutate func(*domainoperation.Operation),
) (
	op domainoperation.Operation,
) {
	op = domainoperation.Operation{
		ID:    id,
		Kind:  domainoperation.ThreadCreate,
		Space: spaceID,
		State: domainoperation.Running,
		Items: submittedItems(),
	}
	if mutate != nil {
		mutate(&op)
	}
	return op
}

type startHeardCase struct {
	name       string
	state      domainfolder.State
	fact       event.Fact
	operations []domainoperation.Operation
	configure  func(*startRig)
	wantLog    []string
	wantFail   string
	wantReason string
	wantErr    error
}

func TestStartHeard(t *testing.T) {
	t.Parallel()
	changed := event.Fact{Name: event.FolderChanged, Space: spaceID, Target: repoFolder}
	started := []string{"start:" + threadID, "finish:" + threadID}
	tests := []startHeardCase{
		{name: "a ready folder starts the thread waiting in it", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, nil)}, wantLog: started},
		{name: "a folder still busy starts nothing", state: domainfolder.Busy("op"), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, nil)}},
		{name: "a folder that failed fails its waiting thread", state: domainfolder.Failed(failedReason), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, nil)}, wantLog: []string{"fail:" + threadID}, wantFail: failedReason, wantReason: failedReason},
		{name: "a thread whose submits have not all returned keeps waiting", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, func(op *domainoperation.Operation) { op.Items = nil })}},
		{name: "a thread placed in another folder is left alone", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(otherThread, nil)}},
		{name: "a settled operation is left alone", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, func(op *domainoperation.Operation) { op.State = domainoperation.Failed })}},
		{name: "an operation of another kind is left alone", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, func(op *domainoperation.Operation) { op.Kind = "folder.remove" })}},
		{name: "an operation of another space is left alone", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, func(op *domainoperation.Operation) { op.Space = "space-2" })}},
		{name: "a fact that is not a folder change is ignored", state: domainfolder.Ready(), fact: event.Fact{Name: event.ThreadDeleted, Space: spaceID, Target: repoFolder}, operations: []domainoperation.Operation{awaiting(threadID, nil)}},
		{name: "an unlistable operation set is an error", state: domainfolder.Ready(), fact: changed, configure: func(r *startRig) { r.snapshotErr = errStore }, wantErr: errStore},
		{name: "a folder change nothing waits on does not read the layout", state: domainfolder.Ready(), fact: changed, configure: func(r *startRig) { r.treeErr = errStore }},
		{name: "an unreadable layout is an error", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, nil)}, configure: func(r *startRig) { r.treeErr = errStore }, wantErr: errStore},
		{name: "a thread that cannot start is reported", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, nil)}, configure: func(r *startRig) { r.startErr = errStore }, wantLog: []string{"start:" + threadID, "fail:" + threadID}, wantFail: errStore.Error(), wantErr: errStore},
		{name: "an undelivered first prompt fails the thread once", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, nil)}, configure: func(r *startRig) { r.startState, r.startErr = "failed", errStore }, wantLog: []string{"start:" + threadID, "fail:" + threadID}, wantFail: errStore.Error(), wantErr: errStore},
		{name: "a failure that cannot be recorded reports both errors", state: domainfolder.Ready(), fact: changed, operations: []domainoperation.Operation{awaiting(threadID, nil)}, configure: func(r *startRig) { r.startErr, r.failErr = errStore, errNeedsApproval }, wantLog: []string{"start:" + threadID, "fail:" + threadID}, wantFail: errStore.Error(), wantErr: errNeedsApproval},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c startHeardCase) check(t *testing.T) {
	t.Parallel()
	rig := &startRig{tree: startTree(t, c.state), operations: c.operations}
	if c.configure != nil {
		c.configure(rig)
	}
	err := launch.New(rig, rig, rig, rig, rig, rig, everyAttempt{}).Heard(context.Background(), c.fact)
	assert.Equal(t, c.wantLog, rig.log)
	assert.Equal(t, c.wantFail != "", len(rig.failures) == 1)
	if c.wantReason != "" {
		assert.Equal(t, problem.Conflict, problem.CodeOf(err))
		assert.Equal(t, c.wantReason, problem.Of(err).Message)
		return
	}
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
}

const (
	threadID = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
	spaceID  = "space-1"
	gitExt   = extension.ID("git")
)

var errStore = errors.New("store failed")

var errNeedsApproval = problem.New(problem.Conflict, "needs approval")

func insertFolder(
	t *testing.T,
	layout tree.Tree,
	held domainfolder.Folder,
	index int,
) tree.Tree {
	t.Helper()
	layout, err := layout.InsertFolder(held, index)
	require.NoError(t, err)
	return layout
}

func ownedFolder(
	t *testing.T,
	id string,
	parent string,
	key string,
	state domainfolder.State,
) domainfolder.Folder {
	t.Helper()
	held, err := domainfolder.New(id, spaceID, domainfolder.ExtensionOwner(gitExt), key)
	require.NoError(t, err)
	held.Parent = parent
	held.State = state
	return held
}

type startRestoreCase struct {
	name        string
	folder      domainfolder.State
	thread      agent.Thread
	mutate      func(*domainoperation.Operation)
	configure   func(*startRig)
	wantLog     []string
	wantStarted bool
	wantErr     error
}

func TestStartRestore(t *testing.T) {
	t.Parallel()
	pending := agent.Thread{ID: threadID, State: thread.PendingState}
	started := []string{"start:" + threadID}
	tests := []startRestoreCase{
		{name: "a thread whose folder stands ready only had to start", folder: domainfolder.Ready(), thread: pending, wantLog: started, wantStarted: true},
		{name: "a thread at the top of its space has no folder to wait for", folder: domainfolder.Ready(), thread: pending, configure: atTheTop, wantLog: started, wantStarted: true},
		{name: "a thread started meanwhile counts as started", folder: domainfolder.Ready(), thread: pending, configure: func(r *startRig) { r.startErr = agent.ErrThreadStarted }, wantLog: started, wantStarted: true},
		{name: "a folder still being made is not ready", folder: domainfolder.Busy("op"), thread: pending},
		{name: "a folder that failed is not ready", folder: domainfolder.Failed(failedReason), thread: pending},
		{name: "a thread that is placed nowhere is left", folder: domainfolder.Ready(), thread: agent.Thread{ID: "nowhere", State: thread.PendingState}},
		{name: "submits that have not all returned are not done", folder: domainfolder.Ready(), thread: pending, mutate: func(op *domainoperation.Operation) { op.Items = nil }},
		{name: "a first prompt is still to be delivered", folder: domainfolder.Ready(), thread: agent.Thread{ID: threadID, State: thread.PendingState, Prompt: "hello"}},
		{name: "a failed thread keeps Retry", folder: domainfolder.Ready(), thread: agent.Thread{ID: threadID, State: thread.FailedState}},
		{name: "an unreadable layout is an error", folder: domainfolder.Ready(), thread: pending, configure: func(r *startRig) { r.treeErr = errStore }, wantErr: errStore},
		{name: "a thread that cannot start is an error", folder: domainfolder.Ready(), thread: pending, configure: func(r *startRig) { r.startErr = errStore }, wantLog: started, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c startRestoreCase) check(t *testing.T) {
	t.Parallel()
	rig := &startRig{tree: startTree(t, c.folder)}
	if c.configure != nil {
		c.configure(rig)
	}
	start := launch.New(rig, rig, rig, rig, rig, rig, everyAttempt{})

	started, err := start.Restore(t.Context(), awaiting(threadID, c.mutate), c.thread)

	require.ErrorIs(t, err, c.wantErr)
	assert.Equal(t, c.wantStarted, started)
	assert.Equal(t, c.wantLog, rig.log)
}

func atTheTop(
	rig *startRig,
) {
	rig.tree = tree.Load(spaceID, nil, map[thread.ID]domainfolder.Placement{threadID: {}})
}

type heldDelivery struct {
	mu         sync.Mutex
	started    bool
	delivering chan struct{}
	delivery   chan error
}

func (h *heldDelivery) Start(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	h.mu.Lock()
	repeat := h.started
	h.started = true
	h.mu.Unlock()
	if repeat {
		return agent.Thread{ID: id, State: "ready"}, fmt.Errorf("start: %w", agent.ErrThreadStarted)
	}
	close(h.delivering)
	if err := <-h.delivery; err != nil {
		return agent.Thread{ID: id, State: "failed"}, err
	}
	return agent.Thread{ID: id, State: "ready"}, nil
}

type drivenTwice struct {
	name  string
	first func(ctx context.Context, start launch.Starter) error
	then  func(ctx context.Context, start launch.Starter) error
}

func runsTheStart(
	ctx context.Context,
	start launch.Starter,
) error {
	_, err := start.Run(ctx, input.Launch{Space: spaceID, Thread: threadID, Folder: repoFolder})
	return err
}

func hearsTheFolder(
	ctx context.Context,
	start launch.Starter,
) error {
	return start.Heard(ctx, event.Fact{Name: event.FolderChanged, Space: spaceID, Target: repoFolder})
}

func (c drivenTwice) check(t *testing.T) {
	t.Parallel()
	rig := &startRig{tree: startTree(t, domainfolder.Ready()), operations: []domainoperation.Operation{awaiting(threadID, nil)}}
	threads := &heldDelivery{delivering: make(chan struct{}), delivery: make(chan error)}
	start := launch.New(rig, rig, rig, rig, threads, rig, everyAttempt{})
	ctx := t.Context()
	answered := make(chan error, 1)
	go func() { answered <- c.first(ctx, start) }()
	<-threads.delivering

	require.NoError(t, c.then(ctx, start))

	assert.NotContains(t, rig.log, "finish:"+threadID)
	assert.Empty(t, rig.failures)
	threads.delivery <- errStore
	require.ErrorIs(t, <-answered, errStore)
	assert.NotContains(t, rig.log, "finish:"+threadID)
}

func TestAStartDrivenTwiceIsFinishedOnlyByTheCallerThatDelivers(t *testing.T) {
	t.Parallel()
	tests := []drivenTwice{
		{name: "the folder changes while the request delivers", first: runsTheStart, then: hearsTheFolder},
		{name: "the request starts while the folder change delivers", first: hearsTheFolder, then: runsTheStart},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type everyAttempt struct{}

func (everyAttempt) During(
	_ context.Context,
	_ string,
	_ int,
	act func() error,
) error {
	return act()
}
