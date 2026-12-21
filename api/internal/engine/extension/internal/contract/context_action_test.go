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
	consent := consent.DiscardWorkAtRisk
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
			call.Consent = &consent
			call.RetryOf = "repo:/old"

			built := newContract().Action(call, tt.origin)

			require.Equal(t, tt.origin, built.Origin)
			require.Equal(t, epoch().Add(ceiling.CallWallClock), built.Deadline)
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
