package fold_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestReadsTurnsAReplyIsSaidWhereItBeganWithItsTurnsEffort(t *testing.T) {
	b := &RowBook{T: t}
	b.Open("T1", "go")
	b.Add(ledgerrow.KindAssistantText, "T1", "", ledgermessage.AssistantText{MessageID: "m1", Index: 0, Text: "par"})
	b.Open("T2", "and then")
	b.Add(ledgerrow.KindAssistantText, "T1", "", ledgermessage.AssistantText{MessageID: "m1", Index: 1, Final: true, Text: "tial"})
	b.Say("A", "sub", "nested")
	b.Add(modelledger.KindTurnEnded, "T1", "", ledgerturn.Ended{Status: "done", RunnerID: "run-1", Effort: "high"})

	got := b.Turns()

	require.Len(t, got, 3)
	assert.Equal(t, []string{"go", "partial", "and then"}, []string{got[0].Text, got[1].Text, got[2].Text})
	assert.Equal(t, "msg-m1", got[1].ID)
	assert.Equal(t, chat.TurnRoleAssistant, got[1].Role)
	assert.Equal(t, "high", got[1].Effort)
}

func TestReadsTurnsEveryMessageSaysWhoWroteIt(t *testing.T) {
	tests := []struct {
		name   string
		origin string
		sent   background.Author
		want   background.Author
	}{
		{name: "sent by an extension", origin: prompt.OriginCrowbar, sent: background.AuthorExtension, want: background.AuthorExtension},
		{name: "a row from before senders", origin: prompt.OriginCrowbar, want: background.AuthorPerson},
		{name: "typed into the agent's terminal", origin: ledgerprompt.OriginProvider, want: background.AuthorPerson},
		{name: "put there by the provider", origin: ledgerprompt.OriginHarness},
		{name: "a note of Crowbar's own", origin: ledgerprompt.OriginNote},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := &RowBook{T: t}
			b.Add(modelledger.KindUserMessage, "T1", "", prompt.UserMessage{
				RequestID: "r1", Text: "go", Origin: tc.origin, Sender: tc.sent,
			})
			b.Add(modelledger.KindTurnStarted, "T1", "", session.TurnStarted{Provider: "p1", RunnerID: "run-1"})
			b.Say("", "m1", "done")

			got := b.Turns()

			require.Len(t, got, 2)
			assert.Equal(t, tc.want, got[0].Author)
			assert.Equal(t, background.AuthorAgent, got[1].Author)
		})
	}
}
