package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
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
		Status: ledgerprompt.StatusPending, At: msg.At, Sender: background.AuthorPerson,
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

func TestPromptBook_AJoinedMessageMayStillOpenATurnOfItsOwn(t *testing.T) {
	var b ledgerprompt.Book
	for _, id := range []string{"r1", "r2", "r3", "r4"} {
		b.Receive(crowbar(t, id, id, "T"+id))
		b.Settle(settle(t, ledgerprompt.Settled{RequestID: id, Consumed: true, Reason: ledgerprompt.ReasonJoinedTurn}))
	}
	before := b.Clone()

	b.Deliver("r2")

	assert.Equal(t, []string{"r3", "r4"}, requestIDs(b.Joined()), "the CLI runs them in order")
	assert.Equal(t, []string{"r1", "r2", "r3", "r4"}, requestIDs(before.Joined()))
	opened, _ := b.Receipt("r2")
	assert.Equal(t, ledgerprompt.StatusDelivered, opened.Status)
	assert.False(t, opened.Consumed)
	assert.Empty(t, opened.Reason)
}

func TestPromptBook_NothingStaysJoinedOnceANewerMessageRuns(t *testing.T) {
	newer := map[string]func(b *ledgerprompt.Book){
		"one crowbar sent": func(b *ledgerprompt.Book) {
			b.Receive(crowbar(t, "r2", "next", "T2"))
			b.Deliver("r2")
		},
		"one typed into the CLI": func(b *ledgerprompt.Book) {
			b.Receive(message(t, "T2", ledgerprompt.UserMessage{Text: "typed", Origin: ledgerprompt.OriginProvider}))
		},
	}
	for name, run := range newer {
		t.Run(name, func(t *testing.T) {
			var b ledgerprompt.Book
			b.Receive(crowbar(t, "r1", "first", "T1"))
			b.Settle(settle(t, ledgerprompt.Settled{RequestID: "r1", Consumed: true, Reason: ledgerprompt.ReasonJoinedTurn}))

			run(&b)

			assert.Empty(t, b.Joined())
		})
	}
}

func requestIDs(
	prompts []ledgerprompt.Prompt,
) (
	ids []string,
) {
	for _, p := range prompts {
		ids = append(ids, p.RequestID)
	}
	return ids
}

func TestPromptBook_KeepsWhoSentAMessage(t *testing.T) {
	tests := []struct {
		name string
		sent background.Author
		want background.Author
	}{
		{name: "an extension", sent: background.AuthorExtension, want: background.AuthorExtension},
		{name: "an agent", sent: background.AuthorAgent, want: background.AuthorAgent},
		{name: "a row written before senders were kept", want: background.AuthorPerson},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var b ledgerprompt.Book

			b.Receive(message(t, "T1", ledgerprompt.UserMessage{
				RequestID: "r1", Text: "hello", Origin: ledgerprompt.OriginCrowbar, Sender: tc.sent,
			}))

			got, ok := b.Receipt("r1")
			require.True(t, ok)
			assert.Equal(t, tc.want, got.Sender)
		})
	}
}

func TestPromptBook_SentBy(t *testing.T) {
	tests := []struct {
		name   string
		sender background.Author
		reason string
		ask    background.Author
		want   bool
	}{
		{"one from before senders were recorded is a person's", "", "", background.AuthorPerson, true},
		{"a person's that failed to arrive still counts", background.AuthorPerson, ledgerprompt.ReasonDeliveryFailed, background.AuthorPerson, true},
		{"an extension's is not a person's", background.AuthorExtension, "", background.AuthorPerson, false},
		{"an agent's is not a person's", background.AuthorAgent, "", background.AuthorPerson, false},
		{"an extension's is the extension's", background.AuthorExtension, "", background.AuthorExtension, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := sentBook(t, tc.sender, tc.reason)

			assert.Equal(t, tc.want, b.SentBy(tc.ask))
		})
	}
}

func sentBook(
	t *testing.T,
	sender background.Author,
	reason string,
) (
	b ledgerprompt.Book,
) {
	t.Helper()
	b.Receive(message(t, "T1", ledgerprompt.UserMessage{
		RequestID: "r1", Text: "hi", Origin: ledgerprompt.OriginCrowbar, Sender: sender,
	}))
	if reason != "" {
		b.Settle(settle(t, ledgerprompt.Settled{RequestID: "r1", Reason: reason}))
	}
	return b
}

func TestPromptBook_KnowsTheLastMessageReceived(t *testing.T) {
	var b ledgerprompt.Book
	_, any := b.Last()
	assert.False(t, any)

	b.Receive(crowbar(t, "r1", "first", "T1"))
	b.Receive(crowbar(t, "r2", "second", "T2"))
	b.Deliver("r1")

	last, any := b.Last()
	require.True(t, any)
	assert.Equal(t, "r2", last.RequestID)
}
