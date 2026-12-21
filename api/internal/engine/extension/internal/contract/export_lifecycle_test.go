package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

func TestActivate(t *testing.T) {
	tests := []struct {
		name   string
		result witabi.Result[witabi.Unit, string]
		is     error
	}{
		{name: "ok", result: witabi.Result[witabi.Unit, string]{}},
		{name: "guest says no", result: witabi.Result[witabi.Unit, string]{Err: "no repo", Failed: true}, is: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: []any{tt.result}}
			built := userContext(t)

			err := newExports(instance).Activate(context.Background(), built)

			require.ErrorIs(t, err, tt.is)
			require.Len(t, instance.calls, 1)
			call := instance.calls[0]
			require.Equal(t, "activate", call.export)
			require.Equal(t, built, call.bound)
			require.True(t, call.hasLimit)
			require.Equal(t, built.Deadline, call.deadline)
			require.Equal(t, uint64(built.Deadline.UnixMilli()), wiredArg(t, call, 0).DeadlineMs)
		})
	}
}

func TestActivateRefusesAContextWithoutOrigin(t *testing.T) {
	instance := &fakeInstance{}

	err := newExports(instance).Activate(context.Background(), model.Context{})

	require.ErrorIs(t, err, fault.ErrInvalid)
	require.Empty(t, instance.calls)
}

func TestActivatePassesTheRuntimeFailure(t *testing.T) {
	instance := &fakeInstance{err: crash.ErrArgument}

	err := newExports(instance).Activate(context.Background(), userContext(t))

	require.ErrorIs(t, err, crash.ErrArgument)
}

func TestDeactivate(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "ok"},
		{name: "runtime failure", err: budget.ErrWallClock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{err: tt.err}

			err := newExports(instance).Deactivate(context.Background())

			require.ErrorIs(t, err, tt.err)
			require.Len(t, instance.calls, 1)
			require.Equal(t, "deactivate", instance.calls[0].export)
			require.Empty(t, instance.calls[0].args)
			require.Equal(t, epoch().Add(ceiling.CallWallClock), instance.calls[0].deadline)
		})
	}
}
