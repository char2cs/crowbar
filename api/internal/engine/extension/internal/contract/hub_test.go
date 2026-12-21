package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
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
			built, err := newContract().Scoping.Event(sampleCall(), tt.event)

			require.NoError(t, err)
			require.Equal(t, mustOrigin(t, origin.KindEvent, tt.event), built.Origin)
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
			_, err := newContract().Scoping.Event(sampleCall(), tt.event)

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
	exports := rig.contract.Calling.Exports(instance)
	built := rig.contract.Scoping.Action(sampleCall(), origin.User())

	for range 2 {
		_, err := exports.Actions.Action(context.Background(), "a", built, "{}")
		require.NoError(t, err)
	}

	require.Equal(t, 1, rig.starter.started)
}
