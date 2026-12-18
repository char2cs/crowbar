package operationhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type testOperationHandleFinishCase struct {
	name      string
	outcome   runtime.OperationsOutcome
	finishErr error
	want      runtime.Error
	succeeded []string
	failed    []string
}

func TestOperationHandleFinish(t *testing.T) {
	text := "Added"
	tests := []testOperationHandleFinishCase{
		{name: "succeeded with text", outcome: runtime.OperationsOutcomeSucceeded{Value: &text}, succeeded: []string{"Added"}},
		{name: "succeeded with none", outcome: runtime.OperationsOutcomeSucceeded{}, succeeded: []string{""}},
		{name: "failed with a reason", outcome: runtime.OperationsOutcomeFailed{Value: "no space"}, failed: []string{"no space"}},
		{
			name:      "after the lease lapsed",
			outcome:   runtime.OperationsOutcomeSucceeded{},
			finishErr: fault.Invalid{Reason: "stale"},
			want:      runtime.ErrorInvalid{Value: "stale"},
			succeeded: []string{""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testOperationHandleFinishCase) run(t *testing.T) {
	rig := newOpsRig()
	handle := rig.open(t)
	rig.finishErr = tt.finishErr

	result, err := handle.Finish(context.Background(), tt.outcome)

	require.NoError(t, err)
	require.Equal(t, tt.succeeded, rig.succeeded)
	require.Equal(t, tt.failed, rig.failed)
	if tt.want != nil {
		require.Equal(t, tt.want, threadtest.FailedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}

type testOperationHandleLeaseCase struct {
	name     string
	progress bool
	state    string
	failure  error
	renewed  []string
	states   []string
}

func TestOperationHandleLease(t *testing.T) {
	tests := []testOperationHandleLeaseCase{
		{name: "progress renews the lease", progress: true, renewed: []string{opID}},
		{name: "a failed renewal surfaces", progress: true, failure: foldertest.AssertErr("gone"), renewed: []string{opID}},
		{name: "save-state keeps what a Retry needs", state: `{"base":"abc"}`, states: []string{`{"base":"abc"}`}},
		{name: "a failed save surfaces", state: "{}", failure: foldertest.AssertErr("disk"), states: []string{"{}"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testOperationHandleLeaseCase) act(
	handle runtime.OperationsOperation,
) error {
	if tt.progress {
		percent := uint8(40)
		return handle.Progress(context.Background(), &percent, "half")
	}
	return handle.SaveState(context.Background(), tt.state)
}

func (tt testOperationHandleLeaseCase) run(t *testing.T) {
	rig := newOpsRig()
	handle := rig.open(t)
	rig.renewErr = tt.failure
	rig.stateErr = tt.failure

	err := tt.act(handle)

	require.Equal(t, tt.failure != nil, err != nil)
	require.Equal(t, tt.renewed, rig.renewed)
	require.Equal(t, tt.states, rig.states)
}

type testOperationHandleCancelledCase struct {
	name      string
	cancelled bool
	failure   error
	want      bool
}

func TestOperationHandleCancelled(t *testing.T) {
	tests := []testOperationHandleCancelledCase{
		{name: "still running"},
		{name: "after the user cancels", cancelled: true, want: true},
		{name: "the poll fails", failure: foldertest.AssertErr("store"), cancelled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testOperationHandleCancelledCase) run(t *testing.T) {
	rig := newOpsRig()
	handle := rig.open(t)
	rig.cancelled = tt.cancelled
	rig.cancelErr = tt.failure

	got, err := handle.Cancelled(context.Background())

	require.Equal(t, tt.failure != nil, err != nil)
	require.Equal(t, tt.want, got)
}

func TestOperationHandleDropIsFree(t *testing.T) {
	rig := newOpsRig()

	require.NoError(t, rig.open(t).Drop(context.Background()))
	require.Empty(t, rig.succeeded)
	require.Empty(t, rig.failed)
}

type testOperationHandleCancelledOpsCase struct {
	name string
	act  func(runtime.OperationsOperation) error
}

func TestOperationHandleRefusesAfterCancel(t *testing.T) {
	tests := []testOperationHandleCancelledOpsCase{
		{name: "progress", act: func(h runtime.OperationsOperation) error {
			percent := uint8(1)
			return h.Progress(context.Background(), &percent, "x")
		}},
		{name: "save-state", act: func(h runtime.OperationsOperation) error {
			return h.SaveState(context.Background(), "{}")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testOperationHandleCancelledOpsCase) run(t *testing.T) {
	rig := newOpsRig()
	handle := rig.open(t)
	rig.cancelled = true

	require.ErrorIs(t, tt.act(handle), fault.ErrCancelled)
	require.Empty(t, rig.renewed)
	require.Empty(t, rig.states)
}

func TestOperationHandleFinishAfterCancel(t *testing.T) {
	rig := newOpsRig()
	handle := rig.open(t)
	rig.cancelled = true

	result, err := handle.Finish(context.Background(), runtime.OperationsOutcomeSucceeded{})

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorCancelled{}, threadtest.FailedWith(t, result))
	require.Empty(t, rig.succeeded)
	require.Empty(t, rig.failed)
}
