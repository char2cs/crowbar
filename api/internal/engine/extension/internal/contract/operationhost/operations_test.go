package operationhost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const opID = "op-7"

type startedOp struct {
	space  string
	kind   operation.Kind
	label  string
	folder model.FolderKey
	thread thread.ID
	origin event.Origin
}

type opsRig struct {
	ledger      keyed.Ledger
	writes      keyed.Writer
	started     []startedOp
	recorded    []string
	startErr    error
	progressed  []string
	states      []string
	stateErr    error
	progressErr error
	cancelled   bool
	cancelErr   error
	succeeded   []string
	failed      []string
	finishErr   error
}

func newOpsRig() *opsRig {
	return &opsRig{ledger: newMemoryLedger()}
}

func (r *opsRig) Start(
	_ context.Context,
	_ extension.ID,
	space string,
	kind operation.Kind,
	label string,
	folder model.FolderKey,
	threadID thread.ID,
	source event.Origin,
) (
	string,
	error,
) {
	r.started = append(r.started, startedOp{space: space, kind: kind, label: label, folder: folder, thread: threadID, origin: source})
	return opID, r.startErr
}

func (r *opsRig) Progress(
	_ context.Context,
	id string,
	percent *uint8,
	text string,
) error {
	r.progressed = append(r.progressed, fmt.Sprintf("%s %d %s", id, *percent, text))
	return r.progressErr
}

func (r *opsRig) Hold(
	string,
) func() {
	return func() {}
}

func (r *opsRig) Lapse(
	_ context.Context,
	_ string,
	_ problem.Problem,
) error {
	return nil
}

func (r *opsRig) SaveState(
	_ context.Context,
	_ string,
	state json.RawMessage,
) error {
	r.states = append(r.states, string(state))
	return r.stateErr
}

func (r *opsRig) Cancelled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return r.cancelled, r.cancelErr
}

func (r *opsRig) Succeed(
	_ context.Context,
	_ string,
	body string,
) error {
	r.succeeded = append(r.succeeded, body)
	return r.finishErr
}

func (r *opsRig) Fail(
	_ context.Context,
	_ string,
	reason string,
) error {
	r.failed = append(r.failed, reason)
	return r.finishErr
}

func (r *opsRig) Writes(
	_ context.Context,
) keyed.Writer {
	return r.writes
}

func (r *opsRig) RecordOperation(
	_ context.Context,
	id string,
) {
	r.recorded = append(r.recorded, id)
}

func (r *opsRig) api() witoperations.Host {
	r.writes = keyed.New(r.ledger, callKey)
	return operationhost.New(gitOwner, operationport.OperationsPorts{
		Starter: r, Lease: r, Cancel: r, Finisher: r, Call: r,
	})
}

func (r *opsRig) ctx() context.Context {
	built := model.Context{SpaceID: spaceID, Origin: event.UserOrigin(), IdempotencyKey: callKey}
	return bound.Bind(context.Background(), built)
}

func (r *opsRig) open(
	t *testing.T,
) witoperations.Operation {
	t.Helper()
	result, err := r.api().Start(r.ctx(), "git.worktree-add", "Adding", nil, nil)
	require.NoError(t, err)
	require.False(t, result.Failed)
	return result.Ok
}

type testOperationsStartCase struct {
	name   string
	kind   string
	folder *string
	thread *string
	fail   error
	want   wittypes.Error
	opened []startedOp
}

func TestOperationsStart(t *testing.T) {
	folder := rigFolderKey
	threadID := string(rigThread)
	tests := []testOperationsStartCase{
		{
			name: "an own kind with a folder and a thread",
			kind: "git.worktree-add", folder: &folder, thread: &threadID,
			opened: []startedOp{{space: spaceID, kind: "git.worktree-add", label: "Adding", folder: rigFolderKey, thread: rigThread, origin: event.UserOrigin()}},
		},
		{name: "an own kind alone", kind: "git.fetch", opened: []startedOp{{space: spaceID, kind: "git.fetch", label: "Adding", origin: event.UserOrigin()}}},
		{name: "another extension's kind", kind: "other.fetch", want: wittypes.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{name: "a kind with no name", kind: "git.", want: wittypes.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{name: "no prefix", kind: "fetch", want: wittypes.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{
			name: "the starter fails",
			kind: "git.fetch", fail: assertErr("busy"),
			want:   wittypes.ErrorFailed{Value: "contract: operations start git.fetch: busy"},
			opened: []startedOp{{space: spaceID, kind: "git.fetch", label: "Adding", origin: event.UserOrigin()}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testOperationsStartCase) run(t *testing.T) {
	rig := newOpsRig()
	rig.startErr = tt.fail

	result, err := rig.api().Start(rig.ctx(), tt.kind, "Adding", tt.folder, tt.thread)

	require.NoError(t, err)
	require.Equal(t, tt.opened, rig.started)
	if tt.want != nil {
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	id, idErr := result.Ok.Id(context.Background())
	require.NoError(t, idErr)
	require.Equal(t, opID, id)
}

func TestOperationsStartBindsTheOpenOperationToTheCall(t *testing.T) {
	rig := newOpsRig()

	_, _ = rig.api().Start(rig.ctx(), "git.merge", "Merging", nil, nil)

	require.Equal(t, []string{opID}, rig.recorded)
}

func TestOperationsStartKeepsTwoStartsOfOneCall(t *testing.T) {
	rig := newOpsRig()
	api := rig.api()

	_, _ = api.Start(rig.ctx(), "git.fetch", "Adding", nil, nil)
	_, _ = api.Start(rig.ctx(), "git.fetch", "Adding", nil, nil)

	require.Len(t, rig.started, 2)
}

func TestOperationsStartReplaysARerunWithTheSameKey(t *testing.T) {
	rig := newOpsRig()

	_, _ = rig.api().Start(rig.ctx(), "git.fetch", "Adding", nil, nil)
	again, err := rig.api().Start(rig.ctx(), "git.fetch", "Adding", nil, nil)

	require.NoError(t, err)
	require.False(t, again.Failed)
	require.Len(t, rig.started, 1)
}

func TestOperationsNeedACallContext(t *testing.T) {
	rig := newOpsRig()

	result, err := rig.api().Start(context.Background(), "git.fetch", "Adding", nil, nil)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorFailed{Value: "the call has no context"}, failedWith(t, result))
}

func failedWith[O any](
	t *testing.T,
	result witabi.Result[O, wittypes.Error],
) wittypes.Error {
	t.Helper()
	require.True(t, result.Failed, "the call should have failed")
	return result.Err
}

func assertErr(
	text string,
) error {
	return plainError(text)
}

func newMemoryLedger() *memoryLedger {
	return &memoryLedger{entries: map[keyed.Key]remembered{}}
}

type memoryLedger struct {
	entries map[keyed.Key]remembered
}

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	entry, ok := l.entries[key]
	if !ok {
		return nil, false, nil
	}
	if !bytes.Equal(entry.args, args) {
		return nil, false, fault.Invalid{Reason: "replay diverged"}
	}
	return entry.result, true, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.entries[key] = remembered{args: args, result: result}
	return nil
}

type remembered struct {
	args   []byte
	result []byte
}

const (
	gitOwner    extension.ID    = "git"
	spaceID                     = "space-1"
	spaceRoot                   = "/work"
	allocated                   = "/home/u/.crowbar/spaces/space-1/git/feat.1"
	callKey     idempotency.Key = "call-1"
	openedOp                    = "op-1"
	repoKey                     = "repo:/work/a"
	worktreeKey                 = "wt:/a"
	threadOne   thread.ID       = "thread-1"
	threadTwo   thread.ID       = "thread-2"
)

const (
	rigThread    thread.ID = "thread-9"
	rigOther     thread.ID = "thread-8"
	rigMinted    thread.ID = "thread-new"
	rigFolderKey           = "wt:/a"
	rigUserDir             = "user-dir"
)

type plainError string

func (e plainError) Error() string { return string(e) }
