package operationhost_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const opID = "op-7"

type startedOp struct {
	space  string
	kind   operation.Kind
	label  string
	folder model.FolderKey
	thread domain.ThreadID
	origin domain.Origin
}

type opsRig struct {
	contract  *contract.Contract
	writes    *keyed.Writes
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
	return &opsRig{contract: scopetest.NewContract()}
}

func (r *opsRig) Start(
	_ context.Context,
	_ domain.ExtensionID,
	space string,
	kind operation.Kind,
	label string,
	folder model.FolderKey,
	thread domain.ThreadID,
	origin domain.Origin,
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
) *keyed.Writes {
	return r.writes
}

func (r *opsRig) RecordOperation(
	_ context.Context,
	id string,
) {
	r.recorded = append(r.recorded, id)
}

func (r *opsRig) api() *operationhost.Operations {
	r.writes = r.contract.KeyedWrites(foldertest.CallKey)
	return operationhost.New(foldertest.GitOwner, operationhost.Ports{
		Starter: r, Lease: r, Cancel: r, Finisher: r, Call: r,
	})
}

func (r *opsRig) ctx() context.Context {
	built := model.Context{SpaceID: foldertest.SpaceID, Origin: domain.UserOrigin(), IdempotencyKey: foldertest.CallKey}
	return bound.Bind(context.Background(), built)
}

func (r *opsRig) open(
	t *testing.T,
) runtime.OperationsOperation {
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
	want   runtime.Error
	opened []startedOp
}

func TestOperationsStart(t *testing.T) {
	folder := threadtest.RigFolderKey
	thread := string(threadtest.RigThread)
	tests := []testOperationsStartCase{
		{
			name: "an own kind with a folder and a thread",
			kind: "git.worktree-add", folder: &folder, thread: &thread,
			opened: []startedOp{{space: foldertest.SpaceID, kind: "git.worktree-add", label: "Adding", folder: threadtest.RigFolderKey, thread: threadtest.RigThread, origin: domain.UserOrigin()}},
		},
		{name: "an own kind alone", kind: "git.fetch", opened: []startedOp{{space: foldertest.SpaceID, kind: "git.fetch", label: "Adding", origin: domain.UserOrigin()}}},
		{name: "another extension's kind", kind: "other.fetch", want: runtime.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{name: "a kind with no name", kind: "git.", want: runtime.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{name: "no prefix", kind: "fetch", want: runtime.ErrorInvalid{Value: "the kind must be <extension-id>.<name>"}},
		{
			name: "the starter fails",
			kind: "git.fetch", fail: foldertest.AssertErr("busy"),
			want:   runtime.ErrorFailed{Value: "contract: operations start git.fetch: busy"},
			opened: []startedOp{{space: foldertest.SpaceID, kind: "git.fetch", label: "Adding", origin: domain.UserOrigin()}},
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
		require.Equal(t, tt.want, threadtest.FailedWith(t, result))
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
	require.Equal(t, runtime.ErrorFailed{Value: "the call has no context"}, threadtest.FailedWith(t, result))
}
