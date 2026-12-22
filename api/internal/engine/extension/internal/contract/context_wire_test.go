package contract_test

import (
	"context"
	"testing"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func wireOf(
	t *testing.T,
	built model.Context,
) wittypes.Context {
	t.Helper()
	instance := &fakeInstance{results: []any{witabi.Result[witabi.Unit, string]{}}}
	require.NoError(t, newExports(instance).Activate(context.Background(), built))
	return wiredArg(t, instance.calls[0], 0)
}

func TestWireOrigin(t *testing.T) {
	tests := []struct {
		name   string
		origin origin.Origin
		want   wittypes.Origin
	}{
		{name: "user", origin: origin.UserOrigin(), want: wittypes.OriginUser{}},
		{name: "agent", origin: mustOrigin(t, origin.OriginKindAgent, "claude"), want: wittypes.OriginAgent{Value: "claude"}},
		{name: "event", origin: mustOrigin(t, origin.OriginKindEvent, "slot"), want: wittypes.OriginEvent{Value: "slot"}},
		{name: "page", origin: mustOrigin(t, origin.OriginKindPage, "review"), want: wittypes.OriginPage{Value: "review"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := newContract().Action(sampleCall(), tt.origin)

			require.Equal(t, tt.want, wireOf(t, built).Origin)
		})
	}
}

func TestWireContextFields(t *testing.T) {
	discard := consent.DiscardWorkAtRisk
	keep := consent.KeepWorkAtRisk
	tests := []struct {
		name    string
		consent *consent.DeleteConsent
		want    *wittypes.DeleteConsent
	}{
		{name: "no consent", consent: nil, want: nil},
		{name: "keep", consent: &keep, want: consentOf(wittypes.DeleteConsentKeepWorkAtRisk)},
		{name: "discard", consent: &discard, want: consentOf(wittypes.DeleteConsentDiscardWorkAtRisk)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := sampleCall()
			call.Consent = tt.consent
			call.Params = []model.Param{{Name: "mode", Value: "x"}}
			call.RetryState = []byte(`{"n":1}`)
			built := newContract().Action(call, origin.UserOrigin())

			wired := wireOf(t, built)

			require.Equal(t, tt.want, wired.Consent)
			require.Equal(t, "host", wired.HostId)
			require.Equal(t, "space-1", wired.SpaceId)
			require.Equal(t, "folder-1", *wired.FolderId)
			require.Equal(t, "thread-1", *wired.ThreadId)
			require.Equal(t, "trace-1", wired.TraceId)
			require.Equal(t, `{"n":1}`, *wired.RetryState)
			require.Equal(t, []witabi.Tuple2[string, string]{{F0: "mode", F1: "x"}}, wired.Params)
			require.Nil(t, wired.Caller)
			require.Nil(t, wired.PendingThreadId)
		})
	}
}

func consentOf(
	consent wittypes.DeleteConsent,
) *wittypes.DeleteConsent {
	return &consent
}
