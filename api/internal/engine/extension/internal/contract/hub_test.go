package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestEventContext(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "event origin is never user", event: "thread.created"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Event(sampleCall(), tt.event)

			require.NoError(t, err)
			require.Equal(t, mustOrigin(t, event.OriginKindEvent, tt.event), built.Origin)
			require.False(t, built.Origin.IsUser())
			require.Equal(t, sampleCall().IdempotencyKey, built.IdempotencyKey)
		})
	}
}

func TestEventContextRefusesAnUnnamedEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "empty event"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newContract().Event(sampleCall(), tt.event)

			require.Error(t, err)
		})
	}
}

func TestHubKeepsPerCallStateAcrossRepeatedCalls(t *testing.T) {
	rig := newImportsRig(t)
	instance := &inspectingInstance{results: []any{witabi.Result[wittypes.ActionResult, wittypes.Error]{}}}
	instance.inspect = func(ctx context.Context) {
		got, err := rig.host.Operations.Start(ctx, "git.merge", "Merge", nil, nil)
		require.NoError(t, err)
		require.False(t, got.Failed)
	}
	exports := rig.contract.Exports(instance, "git", "Demo")
	built := rig.contract.Action(sampleCall(), event.UserOrigin())

	for range 2 {
		_, err := exports.Action(context.Background(), "a", built, "{}")
		require.NoError(t, err)
	}

	require.Equal(t, 1, rig.starter.started)
}

func TestEveryGuestCallHasATrace(t *testing.T) {
	tests := []struct {
		name  string
		given trace.ID
		want  trace.ID
	}{
		{name: "the callers trace is kept", given: "trace-1", want: "trace-1"},
		{name: "a call without one gets one", want: "minted-trace"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := sampleCall()
			call.TraceID = tt.given

			built := newContract().Action(call, event.UserOrigin())

			require.Equal(t, tt.want, built.TraceID)
		})
	}
}
