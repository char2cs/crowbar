package orphan_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
)

func pendingPromptRows(
	t *testing.T,
	runnerID string,
) []ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindUserMessage, "T9", "", prompt.UserMessage{
		RequestID: "q1", Text: "hello", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryAPI, RunnerID: runnerID,
	})
	require.NoError(t, err)
	return []ledger.Row{row}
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
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	defer live.BeginLaunch(c.launching)()
	store := haltfix.StoreWith(t, pendingPromptRows(t, c.promptOwner))
	st, err := swap.NewSwitchOrphans(store, live).Settle(context.Background(), "t1")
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
