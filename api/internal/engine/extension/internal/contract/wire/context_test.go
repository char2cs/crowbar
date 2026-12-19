package wire_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func wireOf(
	t *testing.T,
	built model.Context,
) runtime.Context {
	t.Helper()
	instance := &fakeInstance{Results: []any{runtime.Result[runtime.Unit, string]{}}}
	require.NoError(t, NewExports(instance).Activate(context.Background(), built))
	return WiredArg(t, instance.Calls[0], 0)
}

func TestWireOrigin(t *testing.T) {
	tests := []struct {
		name   string
		origin domain.Origin
		want   runtime.Origin
	}{
		{name: "user", origin: domain.UserOrigin(), want: runtime.OriginUser{}},
		{name: "agent", origin: MustOrigin(t, domain.OriginKindAgent, "claude"), want: runtime.OriginAgent{Value: "claude"}},
		{name: "event", origin: MustOrigin(t, domain.OriginKindEvent, "slot"), want: runtime.OriginEvent{Value: "slot"}},
		{name: "page", origin: MustOrigin(t, domain.OriginKindPage, "review"), want: runtime.OriginPage{Value: "review"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := NewContract().Action(SampleCall(), tt.origin)

			require.Equal(t, tt.want, wireOf(t, built).Origin)
		})
	}
}

func TestWireContextFields(t *testing.T) {
	discard := operation.DiscardWorkAtRisk
	keep := operation.KeepWorkAtRisk
	tests := []struct {
		name    string
		consent *operation.DeleteConsent
		want    *runtime.DeleteConsent
	}{
		{name: "no consent", consent: nil, want: nil},
		{name: "keep", consent: &keep, want: consentOf(runtime.DeleteConsentKeepWorkAtRisk)},
		{name: "discard", consent: &discard, want: consentOf(runtime.DeleteConsentDiscardWorkAtRisk)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := SampleCall()
			call.Consent = tt.consent
			call.Params = []model.Param{{Name: "mode", Value: "x"}}
			call.RetryState = []byte(`{"n":1}`)
			built := NewContract().Action(call, domain.UserOrigin())

			wired := wireOf(t, built)

			require.Equal(t, tt.want, wired.Consent)
			require.Equal(t, "host", wired.HostId)
			require.Equal(t, "space-1", wired.SpaceId)
			require.Equal(t, "folder-1", *wired.FolderId)
			require.Equal(t, "thread-1", *wired.ThreadId)
			require.Equal(t, "trace-1", wired.TraceId)
			require.Equal(t, `{"n":1}`, *wired.RetryState)
			require.Equal(t, []runtime.Tuple2[string, string]{{F0: "mode", F1: "x"}}, wired.Params)
			require.Nil(t, wired.Caller)
			require.Nil(t, wired.PendingThreadId)
		})
	}
}

func consentOf(
	consent runtime.DeleteConsent,
) *runtime.DeleteConsent {
	return &consent
}
