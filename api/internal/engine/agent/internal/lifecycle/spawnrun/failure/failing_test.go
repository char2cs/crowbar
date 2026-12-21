package failure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

func TestSpawnFailureRecord(t *testing.T) {
	tests := []struct {
		name     string
		Err      error
		wantLive bool
	}{
		{name: "no error leaves the runner", wantLive: true},
		{name: "startup exit is reconciled elsewhere", Err: supplier.ErrProviderExitedDuringStartup, wantLive: true},
		{name: "a canceled spawn only drops the runner", Err: context.Canceled},
		{name: "a failed spawn is dropped", Err: errors.New("boom")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := failure.NewSpawnHarness(t)
			require.NoError(t, h.Live.Add(model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}))
			h.Failure.Record(context.Background(), "t1", "r1", tc.Err)
			_, live := h.Live.View("t1")
			require.Equal(t, tc.wantLive, live)
		})
	}
}
