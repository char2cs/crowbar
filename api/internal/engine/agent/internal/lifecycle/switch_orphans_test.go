package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func pendingPromptRows(
	t *testing.T,
	runnerID string,
) []transcript.AliasLedgerRow {
	t.Helper()
	row, err := transcript.LedgerNewRow(transcript.LedgerKindUserMessage, "T9", "", transcript.AliasLedgerUserMessage{
		RequestID: "q1", Text: "hello", Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryAPI, RunnerID: runnerID,
	})
	require.NoError(t, err)
	return []transcript.AliasLedgerRow{row}
}

type switchOrphansCase struct {
	name        string
	promptOwner string
	launching   string
	wantPending int
}

func (c switchOrphansCase) run(
	t *testing.T,
) {
	t.Helper()
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	defer live.BeginLaunch(c.launching)()
	store := storeWith(t, pendingPromptRows(t, c.promptOwner))
	st, err := lifecycle.NewSwitchOrphans(store, live).Settle(context.Background(), "t1")
	require.NoError(t, err)
	require.Len(t, st.PendingPrompts(), c.wantPending)
}

func TestSwitchOrphansSettle(t *testing.T) {
	tests := []switchOrphansCase{
		{name: "the live runner's prompt stays pending", promptOwner: "r1", wantPending: 1},
		{name: "a prompt of a runner that is gone is settled", promptOwner: "ghost"},
		{name: "a prompt of a runner still launching stays pending", promptOwner: "r2", launching: "r2", wantPending: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
