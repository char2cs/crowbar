package operationhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testOperationHandleFinishCase struct {
	name      string
	outcome   witoperations.Outcome
	finishErr error
	want      wittypes.Error
	succeeded []string
	failed    []string
}

func TestOperationHandleFinish(t *testing.T) {
	text := "Added"
	tests := []testOperationHandleFinishCase{
		{name: "succeeded with text", outcome: witoperations.OutcomeSucceeded{Value: &text}, succeeded: []string{"Added"}},
		{name: "succeeded with none", outcome: witoperations.OutcomeSucceeded{}, succeeded: []string{""}},
		{name: "failed with a reason", outcome: witoperations.OutcomeFailed{Value: "no space"}, failed: []string{"no space"}},
		{
			name:      "after the lease lapsed",
			outcome:   witoperations.OutcomeSucceeded{},
			finishErr: fault.Invalid{Reason: "stale"},
			want:      wittypes.ErrorInvalid{Value: "stale"},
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
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}

type testOperationHandleLeaseCase struct {
	name       string
	progress   bool
	state      string
	failure    error
	progressed []string
	states     []string
}

func TestOperationHandleLease(t *testing.T) {
	tests := []testOperationHandleLeaseCase{
		{name: "progress forwards percent and text", progress: true, progressed: []string{opID + " 40 half"}},
		{name: "a failed progress surfaces", progress: true, failure: assertErr("gone"), progressed: []string{opID + " 40 half"}},
		{name: "save-state keeps what a Retry needs", state: `{"base":"abc"}`, states: []string{`{"base":"abc"}`}},
		{name: "a failed save surfaces", state: "{}", failure: assertErr("disk"), states: []string{"{}"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testOperationHandleLeaseCase) act(
	handle witoperations.Operation,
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
	rig.progressErr = tt.failure
	rig.stateErr = tt.failure

	err := tt.act(handle)

	require.Equal(t, tt.failure != nil, err != nil)
	require.Equal(t, tt.progressed, rig.progressed)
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
		{name: "the poll fails", failure: assertErr("store"), cancelled: true},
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
	act  func(witoperations.Operation) error
}

func TestOperationHandleRefusesAfterCancel(t *testing.T) {
	tests := []testOperationHandleCancelledOpsCase{
		{name: "progress", act: func(h witoperations.Operation) error {
			percent := uint8(1)
			return h.Progress(context.Background(), &percent, "x")
		}},
		{name: "save-state", act: func(h witoperations.Operation) error {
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
	require.Empty(t, rig.progressed)
	require.Empty(t, rig.states)
}

func TestOperationHandleFinishAfterCancel(t *testing.T) {
	rig := newOpsRig()
	handle := rig.open(t)
	rig.cancelled = true

	result, err := handle.Finish(context.Background(), witoperations.OutcomeSucceeded{})

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorCancelled{}, failedWith(t, result))
	require.Empty(t, rig.succeeded)
	require.Empty(t, rig.failed)
}
