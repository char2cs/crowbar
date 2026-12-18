package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestSpawnFailureRecord(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantLive bool
	}{
		{name: "no error leaves the runner", wantLive: true},
		{name: "startup exit is reconciled elsewhere", err: lifecycle.ErrProviderExitedDuringStartup, wantLive: true},
		{name: "a canceled spawn only drops the runner", err: context.Canceled},
		{name: "a failed spawn is dropped", err: errors.New("boom")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newSpawnHarness(t)
			require.NoError(t, h.live.Add(session.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}))
			h.failure.Record(context.Background(), "t1", "r1", tc.err)
			_, live := h.live.View("t1")
			require.Equal(t, tc.wantLive, live)
		})
	}
}
