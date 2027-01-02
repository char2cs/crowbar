package turn_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

func offeredAgain(
	t *testing.T,
	c *ChatRows,
) (
	sent string,
) {
	t.Helper()
	sent = Queued(c, "rename it")[0]
	c.Commit(Row(t, ledgerrow.KindPromptSettled, "", "", ledgerprompt.Settled{RequestID: sent, Reason: ledgerprompt.ReasonDeliveryFailed}))
	c.Commit(Row(t, ledgerrow.KindPromptQueued, "", "", ledgerqueue.Message{RequestID: "again", Text: "rename it", RetryOf: sent, First: true}))
	c.Commit(Row(t, ledgerrow.KindQueue, "", "", ledgerqueue.Hold{Phase: ledgerqueue.Held, RequestID: "again", Reason: "request_outcome_uncertain"}))
	return sent
}

type lateCase struct {
	name   string
	before []string
	heard  string
	left   int
	opened bool
}

func (tc lateCase) run(t *testing.T) {
	c := LiveChatRows(t)
	for _, text := range tc.before {
		c.Typed(text)
	}
	sent := offeredAgain(t, c)

	rows, _ := c.Mapped(Received(tc.heard, "pt-1"))

	assert.Len(t, c.St.Queue().Waiting(), tc.left)
	turn, running := c.St.RunningTurn()
	require.True(t, running)
	assert.Equal(t, tc.opened, turn.RequestID == sent)
	copies := slices.Index(Kinds(rows), modelledger.KindUserMessage) + 1
	assert.Equal(t, tc.left, copies, "what arrived late has its row already")
	receipt, _ := c.St.Receipt(sent)
	assert.Equal(t, tc.opened, receipt.Status == prompt.StatusDelivered)
}

func TestRegression_AMessageThatArrivedAfterAllLeavesTheQueue(t *testing.T) {
	tests := []lateCase{
		{name: "its turn runs", heard: "rename it", opened: true},
		{name: "it joined the running turn", before: []string{"count"}, heard: "rename it"},
		{name: "other words are another message", heard: "something else", left: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestRegression_TheSameWordsSentOnPurposeLeaveTheWaitingCopyAlone(t *testing.T) {
	c := LiveChatRows(t)
	offeredAgain(t, c)
	c.Commit(CrowbarPrompt(t, "on-purpose", "rename it", prompt.DeliveryType))

	c.Mapped(Received("rename it", "pt-1"))

	turn, running := c.St.RunningTurn()
	require.True(t, running)
	assert.Equal(t, "on-purpose", turn.RequestID)
	assert.Len(t, c.St.Queue().Waiting(), 1)
}
