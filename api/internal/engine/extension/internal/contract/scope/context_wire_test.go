package scope_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func wireOf(
	t *testing.T,
	built model.Context,
) wittypes.Context {
	t.Helper()
	wired, err := scope.WireContext(built)
	require.NoError(t, err)
	return wired
}

func TestWireOrigin(t *testing.T) {
	tests := []struct {
		name   string
		origin event.Origin
		want   wittypes.Origin
	}{
		{name: "user", origin: event.UserOrigin(), want: wittypes.OriginUser{}},
		{name: "agent", origin: mustOrigin(t, event.OriginKindAgent, "claude"), want: wittypes.OriginAgent{Value: "claude"}},
		{name: "event", origin: mustOrigin(t, event.OriginKindEvent, "slot"), want: wittypes.OriginEvent{Value: "slot"}},
		{name: "page", origin: mustOrigin(t, event.OriginKindPage, "review"), want: wittypes.OriginPage{Value: "review"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := contextFor(tt.origin)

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
			built := contextFor(event.UserOrigin())
			built.Consent = tt.consent
			built.Params = []model.Param{{Name: "mode", Value: "x"}}
			built.RetryState = []byte(`{"n":1}`)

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
	approval wittypes.DeleteConsent,
) *wittypes.DeleteConsent {
	return &approval
}

func contextFor(
	source event.Origin,
) model.Context {
	return model.Context{
		HostID:         "host",
		SpaceID:        "space-1",
		SpaceRoot:      "/work",
		FolderID:       "folder-1",
		FolderKey:      "repo:/a",
		ThreadID:       "thread-1",
		OwnedFolder:    "repo:/",
		Cwd:            "/work/a",
		TraceID:        "trace-1",
		IdempotencyKey: "key-1",
		Origin:         source,
		Deadline:       time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC).Add(ceiling.CallWallClock),
	}
}

func mustOrigin(
	t *testing.T,
	kind string,
	name string,
) event.Origin {
	t.Helper()
	source, err := event.NewOrigin(kind, name)
	require.NoError(t, err)
	return source
}

func TestOptional(t *testing.T) {
	present := "folder-1"
	tests := []struct {
		name  string
		value string
		want  *string
	}{
		{name: "empty is absent", value: "", want: nil},
		{name: "text is present", value: present, want: &present},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := scope.Optional(tt.value)

			require.Equal(t, tt.want, got)
			require.Equal(t, tt.value, scope.Text(got))
		})
	}
}
