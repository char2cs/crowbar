package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func text(
	t *testing.T,
	turnID,
	messageID string,
	index int,
	s string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindAssistantText, turnID, transcript.AssistantText{
		MessageID: messageID, Index: index, Text: s,
	})
}

func finalText(
	t *testing.T,
	index int,
	s string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindAssistantText, "T1", transcript.AssistantText{
		MessageID: "m", Index: index, Final: true, Text: s,
	})
}

func complete(
	t *testing.T,
	turnID,
	messageID,
	s string,
) transcript.Row {
	t.Helper()
	return text(t, turnID, messageID, transcript.IndexComplete, s)
}

func messages(rows []transcript.Row) []transcript.MessageText {
	var f transcript.MessageFold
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
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindAssistantText, "T1", transcript.AssistantText{
		MessageID: messageID, Index: index, Text: s, Reply: reply,
	})
}

func lateFinalText(
	t *testing.T,
	reply string,
	index int,
	s string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindAssistantText, "T1", transcript.AssistantText{
		MessageID: "m", Index: index, Final: true, Text: s, Reply: reply,
	})
}

func turnStart(
	t *testing.T,
	turnID string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindTurnStarted, turnID, transcript.TurnStarted{RunnerID: "run-1", ProviderTurnID: "p-" + turnID})
}

func ended(
	t *testing.T,
	turnID string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindTurnEnded, turnID, transcript.TurnEnded{Status: "done", RunnerID: "run-1"})
}

func texts(messages []transcript.MessageText) (out []string) {
	out = []string{}
	for _, m := range messages {
		if m.Settled {
			out = append(out, m.Text)
		}
	}
	return out
}

func TestMessages_CompleteFinalStreamWins(t *testing.T) {
	got := messages(sequenced(t,
		text(t, "T1", "m", 0, "HEAD "), finalText(t, 1, "AND TAIL"),
		complete(t, "T1", "m", "TAIL"),
	))

	require.Len(t, got, 1)
	assert.Equal(t, "HEAD AND TAIL", got[0].Text)
	assert.True(t, got[0].Settled)
	assert.Equal(t, int64(2), got[0].SettleSeq, "the final chunk settled it; the shorter report changed nothing")
}

func TestMessages_CompleteRowFillsAGappedStream(t *testing.T) {
	got := messages(sequenced(t,
		text(t, "T1", "m", 0, "THE BEGINNING "), finalText(t, 2, "AND THE END"),
		complete(t, "T1", "m", "THE BEGINNING AND THE MIDDLE AND THE END"),
	))

	require.Len(t, got, 1)
	assert.Equal(t, "THE BEGINNING AND THE MIDDLE AND THE END", got[0].Text)
	assert.Equal(t, int64(3), got[0].SettleSeq)
}

func TestMessages_LateFinalChunkAfterTheCompleteRow(t *testing.T) {
	got := messages(sequenced(t,
		text(t, "T1", "m", 0, "SAID "),
		complete(t, "T1", "m", "SAID IN FULL"),
		finalText(t, 1, "IN FULL"),
	))

	require.Len(t, got, 1)
	assert.Equal(t, "SAID IN FULL", got[0].Text, "the full text, never the tail")
}

func TestMessages_DuplicateChunkIndexesAreIgnored(t *testing.T) {
	got := messages(sequenced(t,
		text(t, "T1", "m", 0, "ONE "), text(t, "T1", "m", 0, "ONE "),
		finalText(t, 1, "TWO"),
	))

	require.Len(t, got, 1)
	assert.Equal(t, "ONE TWO", got[0].Text)
}

func TestMessages_AnUnfinishedStreamIsUnsettledUntilItsTurnEnds(t *testing.T) {
	rows := sequenced(t, turnStart(t, "T1"), text(t, "T1", "m", 0, "PART"), ended(t, "T1"))

	running := messages(rows[:2])
	require.Len(t, running, 1)
	assert.False(t, running[0].Settled, "a growing message lives on the socket only")

	done := messages(rows)
	require.Len(t, done, 1)
	assert.True(t, done[0].Settled)
	assert.Equal(t, "PART", done[0].Text)
	assert.Equal(t, int64(3), done[0].SettleSeq, "settled by its turn's end")
}

func TestMessages_AGappedStreamSettlesWithEveryChunkItHas(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), text(t, "T1", "m", 0, "A "), text(t, "T1", "m", 2, "C"),
		row(t, transcript.KindRunnerExited, "", transcript.RunnerExited{RunnerID: "run-1", Reason: "exited"}),
	))

	require.Len(t, got, 1)
	assert.Equal(t, "A C", got[0].Text, "a runner's exit keeps what was said")
	assert.True(t, got[0].Settled)
}

func TestMessages_ChunksOutOfOrderFoldIntoOneMessage(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", transcript.ReplyID("T1"), "ONE TWO THREE"), ended(t, "T1"),
		lateText(t, "m", transcript.ReplyID("T1"), 1, "TWO "),
		lateText(t, "m", transcript.ReplyID("T1"), 0, "ONE "),
		lateFinalText(t, transcript.ReplyID("T1"), 2, "THREE"),
	))

	require.Len(t, got, 1, "arrival order never splits a message")
	assert.Equal(t, transcript.ReplyID("T1"), got[0].Key.MessageID)
	assert.Equal(t, "ONE TWO THREE", got[0].Text)
}

func TestMessages_AReplyIsOneMessageWhicheverOfItsRowsLandsFirst(t *testing.T) {
	for name, rows := range map[string][]transcript.Row{
		"chunk first": {
			turnStart(t, "T1"), finalText(t, 0, "ONE REPLY"),
			complete(t, "T1", "m", "ONE REPLY"), ended(t, "T1"),
		},
		"end first": {
			turnStart(t, "T1"), complete(t, "T1", transcript.ReplyID("T1"), "ONE REPLY"), ended(t, "T1"),
			lateFinalText(t, transcript.ReplyID("T1"), 0, "ONE REPLY"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, []string{"ONE REPLY"}, texts(messages(sequenced(t, rows...))))
		})
	}
}

func TestMessages_ALateExtensionKeepsTheReplysPlaceAndCarriesTheFullText(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", transcript.ReplyID("T1"), "SAID"), ended(t, "T1"),
		lateFinalText(t, transcript.ReplyID("T1"), 0, "SAID IN FULL"),
	))

	require.Len(t, got, 1)
	assert.Equal(t, transcript.ReplyID("T1"), got[0].Key.MessageID)
	assert.Equal(t, "SAID IN FULL", got[0].Text)
	assert.Equal(t, int64(2), got[0].FirstSeq, "the reply keeps its place")
	assert.Equal(t, int64(4), got[0].SettleSeq, "and is listed again once it grew")
}

func TestMessages_ALateMessageWhoseWordsDivergeIsItsOwn(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", transcript.ReplyID("T1"), "SAID"), ended(t, "T1"),
		lateFinalText(t, transcript.ReplyID("T1"), 0, "SOMETHING ELSE"),
	))

	assert.Equal(t, []string{"SAID", "SOMETHING ELSE"}, texts(got))
}

func TestMessages_AnUnfinishedLateStreamJoinsItsReplyAtTheNextEnd(t *testing.T) {
	rows := sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", transcript.ReplyID("T1"), "SAID"), ended(t, "T1"),
		turnStart(t, "T2"),
		lateText(t, "m", transcript.ReplyID("T1"), 0, "SAID IN"),
		lateText(t, "m", transcript.ReplyID("T1"), 1, " FULL"),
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

func TestState_KeepsWhatARetriedChunkIsRecognisedBy(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		text(t, "T1", "m", 0, "A"),
		complete(t, "T1", transcript.ReplyID("T1"), "R"),
		lateText(t, "late", transcript.ReplyID("T1"), 0, "R"),
	))

	turn, ok := st.MessageTurn("", "m")
	require.True(t, ok)
	assert.Equal(t, "T1", turn)
	assert.True(t, st.HasChunk("", "m", 0))
	assert.False(t, st.HasChunk("", "m", 1))
	last, ok := st.LastMessage("T1")
	require.True(t, ok)
	assert.Equal(t, "late", last)
	id, reply, ok := st.Reply("T1")
	require.True(t, ok)
	assert.Equal(t, transcript.ReplyID("T1"), id)
	assert.Equal(t, "R", reply)
	assert.Equal(t, "R", st.WholeText("", id))
	assert.Empty(t, st.WholeText("", "m"), "a message with no complete row holds no whole text")
}

func TestCheck_AnAssistantTextNeedsAMessageAndATurn(t *testing.T) {
	require.NoError(t, transcript.Check(transcript.State{}, complete(t, "T1", "m", "x")))
	require.ErrorIs(t, transcript.Check(transcript.State{}, complete(t, "T1", "", "x")), transcript.ErrMalformedRow)
	require.ErrorIs(t, transcript.Check(transcript.State{}, complete(t, "", "m", "x")), transcript.ErrMalformedRow)
	require.ErrorIs(t, transcript.Check(transcript.State{}, text(t, "T1", "m", -2, "x")), transcript.ErrMalformedRow)
	reasoning := row(t, transcript.KindReasoning, "T1", transcript.Reasoning{Text: "thought"})
	require.NoError(t, transcript.Check(transcript.State{}, reasoning))
}
