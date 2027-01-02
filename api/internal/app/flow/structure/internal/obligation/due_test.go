package obligation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	spaceID  = "s1"
	gitOwner = extension.ID("git")
)

var errBoom = errors.New("boom")

type fakeFolders struct {
	snapshot folder.Snapshot
	err      error
}

func (f fakeFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return f.snapshot, f.err
}

const (
	dueThread  = "t1"
	dueRequest = "m1"
	dueTarget  = "wt"
	dueAction  = "git.branch-out-cut"
	dueRoot    = "/work"
	dueValues  = `{"branch":"feat"}`
	dueNote    = "now on branch feat"
	duePayload = `{"thread":"t1","move":"m1","prepare":"git.branch-out-cut"}`
)

type dueBus struct {
	handler func(ctx context.Context, fact event.Fact) error
	err     error
}

func (b *dueBus) Follow(
	_ context.Context,
	_ string,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	b.handler = handler
	return b.err
}

type dueMoves struct {
	found    extension.DueMove
	open     bool
	waiting  []extension.DueMove
	findErr  error
	parkErr  error
	waitErr  error
	parked   []string
	waitedOn []string
}

func (m *dueMoves) Find(
	context.Context,
	string,
	string,
) (
	move extension.DueMove,
	open bool,
	err error,
) {
	return m.found, m.open, m.findErr
}

func (m *dueMoves) Park(
	_ context.Context,
	id string,
	requestID string,
	note string,
) error {
	m.parked = append(m.parked, id+"@"+requestID+":"+note)
	return m.parkErr
}

func (m *dueMoves) Waiting(
	_ context.Context,
	_ string,
	folderID string,
) (
	[]extension.DueMove,
	error,
) {
	m.waitedOn = append(m.waitedOn, folderID)
	return m.waiting, m.waitErr
}

type dueThreads struct {
	applyErr error
	failErr  error
	applied  []string
	failed   []string
}

func (t *dueThreads) ApplyMove(
	_ context.Context,
	id string,
	requestID string,
	note string,
) error {
	t.applied = append(t.applied, id+"@"+requestID+":"+note)
	return t.applyErr
}

func (t *dueThreads) FailMove(
	_ context.Context,
	id string,
	requestID string,
	reason string,
) error {
	t.failed = append(t.failed, id+"@"+requestID+":"+reason)
	return t.failErr
}

type dueExtensions struct {
	result wittypes.ActionResult
	err    error
	owners []extension.ID
	action []string
	origin []event.Origin
	calls  []shape.CallContext
	values []string
}

func (e *dueExtensions) Prepare(
	_ context.Context,
	id extension.ID,
	action string,
	origin event.Origin,
	call shape.CallContext,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	e.owners = append(e.owners, id)
	e.action = append(e.action, action)
	e.origin = append(e.origin, origin)
	e.calls = append(e.calls, call)
	e.values = append(e.values, values)
	return e.result, e.err
}

type dueSpaces struct {
	err error
}

func (s dueSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: dueRoot}, s.err
}

type dueCompanions struct {
	err     error
	brought []request.BringCompanions
}

func (c *dueCompanions) BringCompanions(
	_ context.Context,
	req request.BringCompanions,
) error {
	c.brought = append(c.brought, req)
	return c.err
}

type dueRig struct {
	bus        *dueBus
	moves      *dueMoves
	threads    *dueThreads
	extensions *dueExtensions
	folders    fakeFolders
	spaces     dueSpaces
	companions *dueCompanions
}

func newDueRig(
	state domainfolder.State,
) *dueRig {
	return &dueRig{
		bus: &dueBus{},
		moves: &dueMoves{
			open: true,
			found: extension.DueMove{
				Thread: dueThread, RequestID: dueRequest, Target: dueTarget, Owner: gitOwner,
				Origin: event.UserOrigin(), Values: dueValues,
			},
		},
		threads:    &dueThreads{},
		extensions: &dueExtensions{result: wittypes.ActionResult{Value: `{"note":"` + dueNote + `"}`}},
		folders:    dueFolders(state),
		companions: &dueCompanions{},
	}
}

func dueFolders(
	state domainfolder.State,
) fakeFolders {
	held := domainfolder.Restore(
		domainfolder.Folder{ID: dueTarget, Space: spaceID, State: state},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
	return fakeFolders{snapshot: folder.Snapshot{Tree: tree.Load(spaceID, []domainfolder.Folder{held}, nil)}}
}

func (r *dueRig) arrange(
	change func(r *dueRig),
) {
	if change != nil {
		change(r)
	}
}

func (r *dueRig) start(
	t *testing.T,
) func(ctx context.Context, fact event.Fact) error {
	t.Helper()
	due := obligation.New(r.bus, r.moves, r.threads, r.extensions, r.folders, r.spaces, r.companions)
	require.NoError(t, due.Start(context.Background()))
	return r.bus.handler
}

func moveDue(
	payload string,
) event.Fact {
	return event.Fact{Name: event.ThreadMoveDue, Target: dueThread, Space: spaceID, Payload: []byte(payload)}
}

func targetChanged(
	target string,
) event.Fact {
	return event.Fact{Name: event.FolderChanged, Target: target, Space: spaceID}
}

func TestDueStart(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())
	rig.bus.err = errBoom
	err := obligation.New(rig.bus, rig.moves, rig.threads, rig.extensions, rig.folders, rig.spaces, rig.companions).Start(context.Background())
	require.ErrorIs(t, err, errBoom)
}

func TestDueMoveDue(t *testing.T) {
	tests := []struct {
		name        string
		state       domainfolder.State
		arrange     func(r *dueRig)
		wantApplied []string
		wantFailed  []string
		wantParked  []string
		wantPrepare int
	}{
		{
			name:        "ready target applies the note the action returned",
			state:       domainfolder.Ready(),
			wantApplied: []string{"t1@m1:" + dueNote},
			wantPrepare: 1,
		},
		{
			name:        "action returning nothing applies without a note",
			state:       domainfolder.Ready(),
			arrange:     func(r *dueRig) { r.extensions.result = wittypes.ActionResult{} },
			wantApplied: []string{"t1@m1:"},
			wantPrepare: 1,
		},
		{
			name:        "failed action fails the move with its reason",
			state:       domainfolder.Ready(),
			arrange:     func(r *dueRig) { r.extensions.err = errors.New("cut refused") },
			wantFailed:  []string{"t1@m1:cut refused"},
			wantPrepare: 1,
		},
		{
			name:        "unreadable result fails the move",
			state:       domainfolder.Ready(),
			arrange:     func(r *dueRig) { r.extensions.result = wittypes.ActionResult{Value: "{"} },
			wantFailed:  []string{"t1@m1:git.branch-out-cut returned an unreadable result: unexpected end of JSON input"},
			wantPrepare: 1,
		},
		{
			name:        "busy target parks the move with its note",
			state:       domainfolder.Busy("op1"),
			wantParked:  []string{"t1@m1:" + dueNote},
			wantPrepare: 1,
		},
		{
			name:        "failed target fails the move with the folder reason",
			state:       domainfolder.Failed("disk full"),
			wantFailed:  []string{"t1@m1:disk full"},
			wantPrepare: 1,
		},
		{
			name:        "move to the space root applies",
			state:       domainfolder.Ready(),
			arrange:     func(r *dueRig) { r.moves.found.Target = "" },
			wantApplied: []string{"t1@m1:" + dueNote},
			wantPrepare: 1,
		},
		{
			name:  "move whose target folder is gone fails",
			state: domainfolder.Ready(),
			arrange: func(r *dueRig) {
				r.moves.found.Target = "other"
			},
			wantFailed:  []string{"t1@m1:The folder this chat was moving to is gone"},
			wantPrepare: 1,
		},
		{
			name:        "apply refusal fails the move",
			state:       domainfolder.Ready(),
			arrange:     func(r *dueRig) { r.threads.applyErr = errors.New("cannot place") },
			wantApplied: []string{"t1@m1:" + dueNote},
			wantFailed:  []string{"t1@m1:cannot place"},
			wantPrepare: 1,
		},
		{
			name:        "a thread that is no longer quiet keeps its move",
			state:       domainfolder.Ready(),
			arrange:     func(r *dueRig) { r.threads.applyErr = ledgermove.ErrWaits },
			wantApplied: []string{"t1@m1:" + dueNote},
			wantPrepare: 1,
		},
		{
			name:        "redelivery of a parked move applies it without preparing again",
			state:       domainfolder.Ready(),
			arrange:     func(r *dueRig) { r.moves.found.Parked, r.moves.found.Note = true, dueNote },
			wantApplied: []string{"t1@m1:" + dueNote},
		},
		{
			name:    "redelivery of a parked move into a busy target parks nothing more",
			state:   domainfolder.Busy("op1"),
			arrange: func(r *dueRig) { r.moves.found.Parked = true },
		},
		{
			name:    "closed move is ignored",
			state:   domainfolder.Ready(),
			arrange: func(r *dueRig) { r.moves.open = false },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDueRig(tc.state)
			rig.arrange(tc.arrange)
			require.NoError(t, rig.start(t)(context.Background(), moveDue(duePayload)))
			assert.Equal(t, tc.wantApplied, rig.threads.applied)
			assert.Equal(t, tc.wantFailed, rig.threads.failed)
			assert.Equal(t, tc.wantParked, rig.moves.parked)
			assert.Len(t, rig.extensions.action, tc.wantPrepare)
		})
	}
}

func TestDueMoveDueCall(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())
	require.NoError(t, rig.start(t)(context.Background(), moveDue(duePayload)))
	require.Len(t, rig.extensions.calls, 1)
	call := rig.extensions.calls[0]
	assert.Equal(t, []extension.ID{gitOwner}, rig.extensions.owners)
	assert.Equal(t, []string{dueAction}, rig.extensions.action)
	assert.Equal(t, []event.Origin{event.UserOrigin()}, rig.extensions.origin)
	assert.Equal(t, []string{dueValues}, rig.extensions.values)
	assert.Equal(t, thread.ID(dueThread), call.ThreadID)
	assert.Equal(t, spaceID, call.SpaceID)
	assert.Equal(t, dueRoot, call.SpaceRoot)
	assert.Equal(t, idempotency.Key("m1/prepare"), call.IdempotencyKey)
}

func TestDueMoveDueCallPlacesTheThread(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())
	repo := domainfolder.Restore(
		domainfolder.Folder{ID: "repo", Space: spaceID, OwnerKey: "repo:/src", Path: "/src"},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
	target := domainfolder.Restore(
		domainfolder.Folder{ID: dueTarget, Space: spaceID, State: domainfolder.Ready()},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
	rig.folders = fakeFolders{snapshot: folder.Snapshot{Tree: tree.Load(
		spaceID,
		[]domainfolder.Folder{repo, target},
		map[thread.ID]domainfolder.Placement{dueThread: {Folder: "repo"}},
	)}}
	require.NoError(t, rig.start(t)(context.Background(), moveDue(duePayload)))
	require.Len(t, rig.extensions.calls, 1)
	call := rig.extensions.calls[0]
	assert.Equal(t, "repo", call.FolderID)
	assert.Equal(t, "/src", call.Cwd)
	assert.Equal(t, shape.FolderKey("repo:/src"), call.FolderKey)
	assert.Equal(t, shape.FolderKey("repo:/src"), call.OwnedFolder)
}

func TestDueMoveDueCallOfAThreadInAUserFolderRunsInTheCheckoutAbove(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())
	repo := domainfolder.Restore(
		domainfolder.Folder{ID: "repo", Space: spaceID, OwnerKey: "repo:/src", Path: "/src"},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
	notes := domainfolder.Restore(
		domainfolder.Folder{ID: "notes", Space: spaceID, Parent: "repo"},
		domainfolder.UserOwner(),
		"",
	)
	target := domainfolder.Restore(
		domainfolder.Folder{ID: dueTarget, Space: spaceID, State: domainfolder.Ready()},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
	rig.folders = fakeFolders{snapshot: folder.Snapshot{Tree: tree.Load(
		spaceID,
		[]domainfolder.Folder{repo, notes, target},
		map[thread.ID]domainfolder.Placement{dueThread: {Folder: "notes"}},
	)}}

	require.NoError(t, rig.start(t)(context.Background(), moveDue(duePayload)))

	require.Len(t, rig.extensions.calls, 1)
	call := rig.extensions.calls[0]
	assert.Equal(t, "notes", call.FolderID)
	assert.Equal(t, "/src", call.Cwd)
	assert.Empty(t, call.FolderKey)
	assert.Equal(t, shape.FolderKey("repo:/src"), call.OwnedFolder)
}

func TestDueMoveDueErrors(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		arrange func(r *dueRig)
	}{
		{name: "undecodable payload", payload: "{"},
		{name: "move lookup", payload: duePayload, arrange: func(r *dueRig) { r.moves.findErr = errBoom }},
		{name: "space lookup", payload: duePayload, arrange: func(r *dueRig) { r.spaces.err = errBoom }},
		{name: "tree read", payload: duePayload, arrange: func(r *dueRig) { r.folders.err = errBoom }},
		{
			name:    "park",
			payload: duePayload,
			arrange: func(r *dueRig) {
				r.folders = dueFolders(domainfolder.Busy("op1"))
				r.moves.parkErr = errBoom
			},
		},
		{name: "fail", payload: duePayload, arrange: func(r *dueRig) {
			r.extensions.err = errors.New("cut refused")
			r.threads.failErr = errBoom
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDueRig(domainfolder.Ready())
			rig.arrange(tc.arrange)
			err := rig.start(t)(context.Background(), moveDue(tc.payload))
			assert.Error(t, err)
		})
	}
}

func TestDueFolderChanged(t *testing.T) {
	waiting := []extension.DueMove{
		{Thread: "t1", RequestID: "m1", Target: dueTarget, Note: dueNote, Parked: true},
		{Thread: "t2", RequestID: "m2", Target: dueTarget},
	}
	tests := []struct {
		name        string
		state       domainfolder.State
		target      string
		wantApplied []string
		wantFailed  []string
		wantWaited  []string
	}{
		{
			name:        "ready folder applies every waiting move",
			state:       domainfolder.Ready(),
			target:      dueTarget,
			wantApplied: []string{"t1@m1:" + dueNote, "t2@m2:"},
			wantWaited:  []string{dueTarget},
		},
		{
			name:       "busy folder waits on",
			state:      domainfolder.Busy("op1"),
			target:     dueTarget,
			wantWaited: []string{dueTarget},
		},
		{
			name:       "failed folder fails every waiting move",
			state:      domainfolder.Failed("disk full"),
			target:     dueTarget,
			wantFailed: []string{"t1@m1:disk full", "t2@m2:disk full"},
			wantWaited: []string{dueTarget},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDueRig(tc.state)
			rig.moves.waiting = waiting
			require.NoError(t, rig.start(t)(context.Background(), targetChanged(tc.target)))
			assert.Equal(t, tc.wantApplied, rig.threads.applied)
			assert.Equal(t, tc.wantFailed, rig.threads.failed)
			assert.Equal(t, tc.wantWaited, rig.moves.waitedOn)
			assert.Empty(t, rig.extensions.action)
		})
	}
}

func TestDueFolderChangedWithNothingWaitingDoesNotReadTheTree(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())
	rig.folders.err = errBoom
	require.NoError(t, rig.start(t)(context.Background(), targetChanged(dueTarget)))
	assert.Empty(t, rig.threads.applied)
}

func TestDueFolderChangedErrors(t *testing.T) {
	tests := []struct {
		name    string
		arrange func(r *dueRig)
	}{
		{name: "tree read", arrange: func(r *dueRig) {
			r.moves.waiting = []extension.DueMove{{Thread: "t1", RequestID: "m1"}}
			r.folders.err = errBoom
		}},
		{name: "waiting lookup", arrange: func(r *dueRig) { r.moves.waitErr = errBoom }},
		{name: "fail", arrange: func(r *dueRig) {
			r.moves.waiting = []extension.DueMove{{Thread: "t1", RequestID: "m1"}}
			r.threads.applyErr = errors.New("cannot place")
			r.threads.failErr = errBoom
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDueRig(domainfolder.Ready())
			rig.arrange(tc.arrange)
			assert.Error(t, rig.start(t)(context.Background(), targetChanged(dueTarget)))
		})
	}
}

func TestDueIgnoresOtherFacts(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())
	fact := event.Fact{Name: event.ThreadMoved, Target: dueThread, Space: spaceID}
	require.NoError(t, rig.start(t)(context.Background(), fact))
	assert.Empty(t, rig.threads.applied)
	assert.Empty(t, rig.threads.failed)
}

func TestRegression_TheThreadsBelowComeAlongWithAPreparedMove(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())

	require.NoError(t, rig.start(t)(context.Background(), moveDue(duePayload)))

	assert.Equal(t, []request.BringCompanions{
		{Space: spaceID, Thread: dueThread, Folder: dueTarget, RequestID: dueRequest},
	}, rig.companions.brought)
	assert.Len(t, rig.threads.applied, 1)
}

func TestDue_AThreadBelowThatCannotComeAlongKeepsTheThreadWhereItIs(t *testing.T) {
	rig := newDueRig(domainfolder.Ready())
	rig.companions.err = errBoom

	require.NoError(t, rig.start(t)(context.Background(), moveDue(duePayload)))

	assert.Empty(t, rig.threads.applied)
	assert.Equal(t, []string{"t1@m1:boom"}, rig.threads.failed)
}
