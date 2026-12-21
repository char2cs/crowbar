package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestActionContext(t *testing.T) {
	approval := consent.DiscardWorkAtRisk
	tests := []struct {
		name   string
		origin origin.Origin
	}{
		{name: "user action", origin: origin.User()},
		{name: "page action", origin: mustOrigin(t, origin.KindPage, "tab")},
		{name: "stored agent origin of a queued move", origin: mustOrigin(t, origin.KindAgent, "claude")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := sampleCall()
			call.Params = []model.Param{{Name: "mode", Value: "import"}}
			call.PendingThreadID = "pending-1"
			call.RetryState = []byte(`{"a":1}`)
			call.Consent = &approval
			call.RetryOf = "repo:/old"

			built := newContract().Scoping.Action(call, tt.origin)

			require.Equal(t, tt.origin, built.Origin)
			require.Equal(t, epoch().Add(ceiling.CallWallClock), built.Deadline)
			require.Equal(t, call.IdempotencyKey, built.IdempotencyKey)
			require.Equal(t, call.Params, built.Params)
			require.Equal(t, call.PendingThreadID, built.PendingThreadID)
			require.JSONEq(t, `{"a":1}`, string(built.RetryState))
			require.Equal(t, &approval, built.Consent)
			require.Equal(t, call.RetryOf, built.RetryOf)
			require.Equal(t, call.FolderKey, built.FolderKey)
			require.Equal(t, call.OwnedFolder, built.OwnedFolder)
			require.Equal(t, call.Cwd, built.Cwd)
			require.Equal(t, call.TraceID, built.TraceID)
		})
	}
}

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

func TestSlotContext(t *testing.T) {
	tests := []struct {
		name   string
		origin origin.Origin
	}{
		{name: "pulled slot is an event origin", origin: mustOrigin(t, origin.KindEvent, "slot")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Scoping.Slot(sampleCall())

			require.NoError(t, err)
			require.Equal(t, tt.origin, built.Origin)
			require.False(t, built.Origin.IsUser())
			require.Equal(t, epoch().Add(ceiling.SlotHardStop), built.Deadline)
			require.Equal(t, "space-1", built.SpaceID)
			require.Equal(t, "/work", built.SpaceRoot)
		})
	}
}

func TestToolContext(t *testing.T) {
	tests := []struct {
		name     string
		provider string
	}{
		{name: "agent origin names the provider", provider: "claude"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Calling.Tool(sampleCall(), tt.provider)

			require.NoError(t, err)
			require.Equal(t, mustOrigin(t, origin.KindAgent, tt.provider), built.Origin)
			require.Equal(t, epoch().Add(ceiling.CallWallClock), built.Deadline)
		})
	}
}

func TestToolContextRefusesAnUnnamedProvider(t *testing.T) {
	tests := []struct {
		name     string
		provider string
	}{
		{name: "empty provider"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newContract().Calling.Tool(sampleCall(), tt.provider)

			require.Error(t, err)
		})
	}
}
