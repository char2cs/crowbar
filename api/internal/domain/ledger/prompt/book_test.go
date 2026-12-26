package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func message(
	t *testing.T,
	turnID string,
	m ledgerprompt.UserMessage,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindUserMessage, turnID, "", m)
	require.NoError(t, err)
	return r
}

func crowbar(
	t *testing.T,
	requestID,
	text,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return message(t, turnID, ledgerprompt.UserMessage{
		RequestID: requestID, Text: text, Origin: ledgerprompt.OriginCrowbar, Delivery: ledgerprompt.DeliveryRestart,
	})
}

func settle(
	t *testing.T,
	s ledgerprompt.Settled,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindPromptSettled, "", "", s)
	require.NoError(t, err)
	return r
}

func TestPromptBook_CarriesWhatTheUserMessageRecorded(t *testing.T) {
	var b ledgerprompt.Book
	msg := message(t, "T1", ledgerprompt.UserMessage{
		RequestID: "r1", Text: "hello", Origin: ledgerprompt.OriginCrowbar,
		Delivery: ledgerprompt.DeliveryType, RunnerID: "run-1", Dispatch: "hello, escaped",
	})

	b.Receive(msg)

	got, ok := b.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, ledgerprompt.Prompt{
		RequestID: "r1", TurnID: "T1", Text: "hello", Dispatch: "hello, escaped", Delivery: "type", RunnerID: "run-1",
		Status: ledgerprompt.StatusPending, At: msg.At,
	}, got)
	assert.True(t, b.Waiting())
}

func TestPromptBook_RecordsAConsumedSettle(t *testing.T) {
	var b ledgerprompt.Book
	b.Receive(crowbar(t, "r1", "/compact", "T1"))

	b.Settle(settle(t, ledgerprompt.Settled{RequestID: "r1", Consumed: true, Reason: ledgerprompt.ReasonProviderBuiltin}))

	got, ok := b.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, ledgerprompt.StatusSettled, got.Status)
	assert.True(t, got.Consumed)
	assert.Equal(t, ledgerprompt.ReasonProviderBuiltin, got.Reason)
	assert.False(t, b.Waiting())
}

func TestPromptBook_ProviderAndHarnessOriginLeaveNoReceipt(t *testing.T) {
	var b ledgerprompt.Book
	b.Receive(crowbar(t, "r1", "a", "T1"))
	b.Receive(message(t, "T2", ledgerprompt.UserMessage{Text: "typed", Origin: ledgerprompt.OriginProvider}))
	b.Receive(message(t, "T3", ledgerprompt.UserMessage{Text: "<agent-message>", Origin: ledgerprompt.OriginHarness}))

	pending := b.Pending()
	require.Len(t, pending, 1)
	assert.Equal(t, "r1", pending[0].RequestID)
	assert.Equal(t, ledgerprompt.StatusPending, pending[0].Status)
	_, ok := b.Receipt("")
	assert.False(t, ok, "a provider or harness message is no crowbar prompt")
}

func TestPromptBook_PendingPromptsAreOldestFirst(t *testing.T) {
	var b ledgerprompt.Book
	b.Receive(crowbar(t, "r1", "a", "T1"))
	b.Receive(crowbar(t, "r2", "b", "T2"))
	b.Receive(crowbar(t, "r3", "c", "T3"))

	b.Deliver("r2")

	pending := b.Pending()
	require.Len(t, pending, 2)
	assert.Equal(t, []string{"r1", "r3"}, []string{pending[0].RequestID, pending[1].RequestID})
	delivered, _ := b.Receipt("r2")
	assert.Equal(t, ledgerprompt.StatusDelivered, delivered.Status)
}

func TestPromptBook_LateRowsChangeNothing(t *testing.T) {
	var b ledgerprompt.Book
	b.Receive(crowbar(t, "r1", "a", "T1"))
	b.Deliver("r1")

	b.Deliver("unknown")
	b.Settle(settle(t, ledgerprompt.Settled{RequestID: "r1", Reason: ledgerprompt.ReasonRunnerExited}))
	b.Settle(settle(t, ledgerprompt.Settled{RequestID: "unknown"}))
	b.Receive(crowbar(t, "r1", "a different text", "T5"))
	b.Receive(ledgerrow.Row{Kind: ledgerrow.KindUserMessage, Body: []byte("{")})
	b.Settle(ledgerrow.Row{Kind: ledgerrow.KindPromptSettled, Body: []byte("{")})

	got, ok := b.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, ledgerprompt.StatusDelivered, got.Status)
	assert.Equal(t, "a", got.Text)
	assert.Equal(t, "T1", got.TurnID)
	assert.Empty(t, got.Reason)
	_, ok = b.Receipt("unknown")
	assert.False(t, ok)
	assert.Empty(t, b.Pending())
}

func TestPromptBook_CloneIsIndependentOfTheOriginal(t *testing.T) {
	var b ledgerprompt.Book
	b.Receive(crowbar(t, "r1", "a", "T1"))
	clone := b.Clone()

	b.Deliver("r1")

	got, _ := clone.Receipt("r1")
	assert.Equal(t, ledgerprompt.StatusPending, got.Status)
	assert.Len(t, clone.Pending(), 1)
}
