package scope_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestNewBuildsAContractThatKeysWrites(t *testing.T) {
	tests := []struct {
		name string
		key  domain.IdempotencyKey
	}{
		{name: "call key", key: "key-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotNil(t, scopetest.NewContract().KeyedWrites(tt.key))
		})
	}
}

func TestActionContext(t *testing.T) {
	consent := operation.DiscardWorkAtRisk
	tests := []struct {
		name   string
		origin domain.Origin
	}{
		{name: "user action", origin: domain.UserOrigin()},
		{name: "page action", origin: scopetest.MustOrigin(t, domain.OriginKindPage, "tab")},
		{name: "stored agent origin of a queued move", origin: scopetest.MustOrigin(t, domain.OriginKindAgent, "claude")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := scopetest.SampleCall()
			call.Params = []model.Param{{Name: "mode", Value: "import"}}
			call.PendingThreadID = "pending-1"
			call.RetryState = []byte(`{"a":1}`)
			call.Consent = &consent
			call.RetryOf = "repo:/old"

			built := scopetest.NewContract().Action(call, tt.origin)

			require.Equal(t, tt.origin, built.Origin)
			require.Equal(t, scopetest.Epoch().Add(ceiling.CallWallClock), built.Deadline)
			require.Equal(t, call.IdempotencyKey, built.IdempotencyKey)
			require.Equal(t, call.Params, built.Params)
			require.Equal(t, call.PendingThreadID, built.PendingThreadID)
			require.JSONEq(t, `{"a":1}`, string(built.RetryState))
			require.Equal(t, &consent, built.Consent)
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
			built, err := scopetest.NewContract().Event(scopetest.SampleCall(), tt.event)

			require.NoError(t, err)
			require.Equal(t, scopetest.MustOrigin(t, domain.OriginKindEvent, tt.event), built.Origin)
			require.False(t, built.Origin.IsUser())
			require.Equal(t, scopetest.SampleCall().IdempotencyKey, built.IdempotencyKey)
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
			_, err := scopetest.NewContract().Event(scopetest.SampleCall(), tt.event)

			require.Error(t, err)
		})
	}
}

func TestServeContext(t *testing.T) {
	root := scopetest.MustOrigin(t, domain.OriginKindAgent, "claude")
	tests := []struct {
		name     string
		consumer domain.ExtensionID
		ordinal  int
		key      domain.IdempotencyKey
	}{
		{name: "callee inherits the callers scope", consumer: "deploy", ordinal: 2, key: "key-1/interop-2"},
		{name: "first interop call", consumer: "deploy", key: "key-1/interop-0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := scopetest.NewContract()
			caller := c.Action(scopetest.SampleCall(), root)

			built, next, err := c.Serve(caller, tt.consumer, tt.ordinal, scope.Chain{})

			require.NoError(t, err)
			require.Equal(t, 1, next.Depth())
			require.Equal(t, root, built.Origin)
			require.Equal(t, tt.consumer, built.Caller)
			require.Equal(t, caller.Deadline, built.Deadline)
			require.Equal(t, caller.TraceID, built.TraceID)
			require.Equal(t, caller.HostID, built.HostID)
			require.Equal(t, caller.SpaceID, built.SpaceID)
			require.Equal(t, caller.SpaceRoot, built.SpaceRoot)
			require.Equal(t, tt.key, built.IdempotencyKey)
			require.Empty(t, built.Params)
			require.Empty(t, built.FolderID)
			require.Empty(t, built.FolderKey)
			require.Empty(t, built.ThreadID)
			require.Empty(t, built.Cwd)
		})
	}
}

func TestServeContextRefusesLoops(t *testing.T) {
	tests := []struct {
		name     string
		path     []domain.ExtensionID
		consumer domain.ExtensionID
	}{
		{name: "consumer already in the chain", path: []domain.ExtensionID{"deploy"}, consumer: "deploy"},
		{name: "chain at the depth cap", path: []domain.ExtensionID{"a", "b", "c", "d"}, consumer: "e"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := scopetest.NewContract()
			caller := c.Action(scopetest.SampleCall(), domain.UserOrigin())
			chain, err := scopetest.Descend(tt.path)
			require.NoError(t, err)

			_, next, err := c.Serve(caller, tt.consumer, 0, chain)

			require.ErrorIs(t, err, verdict.ErrDenied)
			require.Equal(t, chain.Depth(), next.Depth())
		})
	}
}

func TestSignalContext(t *testing.T) {
	tests := []struct {
		name   string
		signal string
	}{
		{name: "signal origin is the signal name", signal: "fs.changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := scopetest.NewContract().Signal(scopetest.SampleCall(), tt.signal)

			require.NoError(t, err)
			require.Equal(t, scopetest.MustOrigin(t, domain.OriginKindEvent, tt.signal), built.Origin)
			require.False(t, built.Origin.IsUser())
		})
	}
}

func TestSlotContext(t *testing.T) {
	tests := []struct {
		name   string
		origin domain.Origin
	}{
		{name: "pulled slot is an event origin", origin: scopetest.MustOrigin(t, domain.OriginKindEvent, "slot")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := scopetest.NewContract().Slot(scopetest.SampleCall())

			require.NoError(t, err)
			require.Equal(t, tt.origin, built.Origin)
			require.False(t, built.Origin.IsUser())
			require.Equal(t, scopetest.Epoch().Add(ceiling.SlotHardStop), built.Deadline)
			require.Equal(t, "space-1", built.SpaceID)
			require.Equal(t, "/work", built.SpaceRoot)
		})
	}
}

func TestTimerContext(t *testing.T) {
	tests := []struct {
		name  string
		timer string
		want  string
	}{
		{name: "timer origin carries the timer id", timer: "forge-poll", want: "timer:forge-poll"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := scopetest.NewContract().Timer(scopetest.SampleCall(), tt.timer)

			require.NoError(t, err)
			require.Equal(t, scopetest.MustOrigin(t, domain.OriginKindEvent, tt.want), built.Origin)
			require.False(t, built.Origin.IsUser())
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
			built, err := scopetest.NewContract().Tool(scopetest.SampleCall(), tt.provider)

			require.NoError(t, err)
			require.Equal(t, scopetest.MustOrigin(t, domain.OriginKindAgent, tt.provider), built.Origin)
			require.Equal(t, scopetest.Epoch().Add(ceiling.CallWallClock), built.Deadline)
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
			_, err := scopetest.NewContract().Tool(scopetest.SampleCall(), tt.provider)

			require.Error(t, err)
		})
	}
}
