package fold_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
)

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
		row(t, ledgerrow.KindRunnerExited, "", runner.Exited{RunnerID: "run-1", Reason: "exited"}),
	))

	require.Len(t, got, 1)
	assert.Equal(t, "A C", got[0].Text, "a runner's exit keeps what was said")
	assert.True(t, got[0].Settled)
}

func TestMessages_ChunksOutOfOrderFoldIntoOneMessage(t *testing.T) {
	got := messages(sequenced(t,
		turnStart(t, "T1"), complete(t, "T1", ledgermessage.ReplyID("T1"), "ONE TWO THREE"), ended(t, "T1"),
		lateText(t, "m", ledgermessage.ReplyID("T1"), 1, "TWO "),
		lateText(t, "m", ledgermessage.ReplyID("T1"), 0, "ONE "),
		lateFinalText(t, ledgermessage.ReplyID("T1"), 2, "THREE"),
	))

	require.Len(t, got, 1, "arrival order never splits a message")
	assert.Equal(t, ledgermessage.ReplyID("T1"), got[0].Key.MessageID)
	assert.Equal(t, "ONE TWO THREE", got[0].Text)
}
