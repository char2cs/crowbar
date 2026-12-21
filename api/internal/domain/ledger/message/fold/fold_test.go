package fold_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message/fold"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func sequenced(
	t *testing.T,
	rows ...ledgerrow.Row,
) []ledgerrow.Row {
	t.Helper()
	for i := range rows {
		rows[i].ChatID = "c1"
		rows[i].Seq = int64(i + 1)
	}
	return rows
}

func row[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID string,
	body B,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return r
}

func text(
	t *testing.T,
	turnID,
	messageID string,
	index int,
	s string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindAssistantText, turnID, ledgermessage.AssistantText{
		MessageID: messageID, Index: index, Text: s,
	})
}

func finalText(
	t *testing.T,
	index int,
	s string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindAssistantText, "T1", ledgermessage.AssistantText{
		MessageID: "m", Index: index, Final: true, Text: s,
	})
}

func complete(
	t *testing.T,
	turnID,
	messageID,
	s string,
) ledgerrow.Row {
	t.Helper()
	return text(t, turnID, messageID, ledgermessage.IndexComplete, s)
}

func messages(rows []ledgerrow.Row) []ledgermessage.Content {
	var f fold.Fold
	for _, r := range rows {
		f.Apply(r)
	}
	return f.Messages()
}

func lateText(
	t *testing.T,
	messageID,
	reply string,
	index int,
	s string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindAssistantText, "T1", ledgermessage.AssistantText{
		MessageID: messageID, Index: index, Text: s, Reply: reply,
	})
}

func lateFinalText(
	t *testing.T,
	reply string,
	index int,
	s string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindAssistantText, "T1", ledgermessage.AssistantText{
		MessageID: "m", Index: index, Final: true, Text: s, Reply: reply,
	})
}

func turnStart(
	t *testing.T,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindTurnStarted, turnID, ledgerturn.Started{RunnerID: "run-1", ProviderTurnID: "p-" + turnID})
}

func ended(
	t *testing.T,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindTurnEnded, turnID, ledgerturn.Ended{Status: "done", RunnerID: "run-1"})
}

func texts(messages []ledgermessage.Content) (out []string) {
	out = []string{}
	for _, m := range messages {
		if m.Settled {
			out = append(out, m.Text)
		}
	}
	return out
}

func TestMessages_AReplyIsOneMessageWhicheverOfItsRowsLandsFirst(t *testing.T) {
	for name, rows := range map[string][]ledgerrow.Row{
		"chunk first": {
			turnStart(t, "T1"), finalText(t, 0, "ONE REPLY"),
			complete(t, "T1", "m", "ONE REPLY"), ended(t, "T1"),
		},
		"end first": {
			turnStart(t, "T1"), complete(t, "T1", ledgermessage.ReplyID("T1"), "ONE REPLY"), ended(t, "T1"),
			lateFinalText(t, ledgermessage.ReplyID("T1"), 0, "ONE REPLY"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, []string{"ONE REPLY"}, texts(messages(sequenced(t, rows...))))
		})
	}
}

func TestMessages_ALateExtensionKeepsTheReplysPlaceAndCarriesTheFullText(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", ledgermessage.ReplyID("T1"), "SAID"), ended(t, "T1"),
		lateFinalText(t, ledgermessage.ReplyID("T1"), 0, "SAID IN FULL"),
	))

	require.Len(t, got, 1)
	assert.Equal(t, ledgermessage.ReplyID("T1"), got[0].Key.MessageID)
	assert.Equal(t, "SAID IN FULL", got[0].Text)
	assert.Equal(t, int64(2), got[0].FirstSeq, "the reply keeps its place")
	assert.Equal(t, int64(4), got[0].SettleSeq, "and is listed again once it grew")
}

func TestMessages_ALateMessageWhoseWordsDivergeIsItsOwn(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", ledgermessage.ReplyID("T1"), "SAID"), ended(t, "T1"),
		lateFinalText(t, ledgermessage.ReplyID("T1"), 0, "SOMETHING ELSE"),
	))

	assert.Equal(t, []string{"SAID", "SOMETHING ELSE"}, texts(got))
}

func TestMessages_AnUnfinishedLateStreamJoinsItsReplyAtTheNextEnd(t *testing.T) {
	rows := sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", ledgermessage.ReplyID("T1"), "SAID"), ended(t, "T1"),
		turnStart(t, "T2"),
		lateText(t, "m", ledgermessage.ReplyID("T1"), 0, "SAID IN"),
		lateText(t, "m", ledgermessage.ReplyID("T1"), 1, " FULL"),
		ended(t, "T2"),
	)

	before := messages(rows[:6])
	assert.Equal(t, []string{"SAID"}, texts(before), "unsettled, it is shown under the reply's id on the socket")

	after := messages(rows)
	require.Len(t, after, 1)
	assert.Equal(t, "T1", after[0].Key.TurnID, "it never touches the next turn")
	assert.Equal(t, "SAID IN FULL", after[0].Text)
}

func TestMessages_ALateFinalChunkAfterTheNextTurnOpenedJoinsItsMessage(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), text(t, "T1", "m", 0, "HALF "), ended(t, "T1"),
		turnStart(t, "T2"),
		finalText(t, 1, "AND WHOLE"),
	))

	require.Len(t, got, 1, "no second message")
	assert.Equal(t, "HALF AND WHOLE", got[0].Text)
	assert.Equal(t, int64(5), got[0].SettleSeq)
}
