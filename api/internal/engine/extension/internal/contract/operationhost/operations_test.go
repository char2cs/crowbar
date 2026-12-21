package operationhost_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
	origin origin.Origin
}

type opsRig struct {
	contract  *contract.Contract
	writes    *contract.KeyedWrites
	started   []startedOp
	recorded  []string
	startErr  error
	renewed   []string
	states    []string
	stateErr  error
	renewErr  error
	cancelled bool
	cancelErr error
	succeeded []string
	failed    []string
	finishErr error
}

func newOpsRig() *opsRig {
	return &opsRig{contract: newContract()}
}

func (r *opsRig) Start(
	_ context.Context,
	_ extension.ID,
	space string,
	kind operation.Kind,
	label string,
	folder model.FolderKey,
	thread thread.ID,
	origin origin.Origin,
) (
	string,
	error,
) {
	r.started = append(r.started, startedOp{space: space, kind: kind, label: label, folder: folder, thread: thread, origin: origin})
	return opID, r.startErr
}

func (r *opsRig) Renew(
	_ context.Context,
	id string,
) error {
	r.renewed = append(r.renewed, id)
	return r.renewErr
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
) *contract.KeyedWrites {
	return r.writes
}

func (r *opsRig) RecordOperation(
	_ context.Context,
	id string,
) {
	r.recorded = append(r.recorded, id)
}

func (r *opsRig) api() *operationhost.Operations {
	r.writes = r.contract.KeyedWrites(callKey)
	return operationhost.NewOperations(gitOwner, operationhost.OperationsPorts{
		Starter: r, Lease: r, Cancel: r, Finisher: r, Call: r,
	})
}

func (r *opsRig) ctx() context.Context {
	built := model.Context{SpaceID: spaceID, Origin: origin.User(), IdempotencyKey: callKey}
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
	thread := string(rigThread)
	tests := []testOperationsStartCase{
		{
			name: "an own kind with a folder and a thread",
			kind: "git.worktree-add", folder: &folder, thread: &thread,
			opened: []startedOp{{space: spaceID, kind: "git.worktree-add", label: "Adding", folder: rigFolderKey, thread: rigThread, origin: origin.User()}},
		},
		{name: "an own kind alone", kind: "git.fetch", opened: []startedOp{{space: spaceID, kind: "git.fetch", label: "Adding", origin: origin.User()}}},
		{name: "another extension's kind", kind: "other.fetch", want: wittypes.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{name: "a kind with no name", kind: "git.", want: wittypes.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{name: "no prefix", kind: "fetch", want: wittypes.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{
			name: "the starter fails",
			kind: "git.fetch", fail: assertErr("busy"),
			want:   wittypes.ErrorFailed{Value: "contract: operations start git.fetch: busy"},
			opened: []startedOp{{space: spaceID, kind: "git.fetch", label: "Adding", origin: origin.User()}},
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
