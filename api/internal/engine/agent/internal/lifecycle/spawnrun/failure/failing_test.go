package failure_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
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

func TestSpawnFailureRecordSaysWhyTheAgentNeverStarted(t *testing.T) {
	h := failure.NewSpawnHarness(t)
	sent, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", prompt.UserMessage{
		RequestID: "req-1", Text: "hello", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryRestart, RunnerID: "r1",
	})
	require.NoError(t, err)
	_, _, err = h.Store.Append(context.Background(), "t1", sent)
	require.NoError(t, err)
	gone := flow.NewNotStarted(problem.AgentNotStarted, "This folder is gone", errors.New("stat /x: no such file"))

	h.Failure.Record(context.Background(), "t1", "r1", fmt.Errorf("spawn: %w", gone))

	state, err := h.Store.State(context.Background(), "t1")
	require.NoError(t, err)
	receipt, ok := state.Receipt("req-1")
	require.True(t, ok)
	require.Equal(t, prompt.ReasonNotStarted, receipt.Reason)
	require.Equal(t, "This folder is gone", h.Store.ExitDetail(t))
}
