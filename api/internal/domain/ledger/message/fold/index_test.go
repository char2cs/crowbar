package fold_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message/fold"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func index(rows ...ledgerrow.Row) (i fold.Index) {
	for _, r := range rows {
		i.Apply(r)
	}
	return i
}

func TestIndex_KeepsWhatARetriedChunkIsRecognisedBy(t *testing.T) {
	i := index(
		text(t, "T1", "m", 0, "A"),
		complete(t, "T1", ledgermessage.ReplyID("T1"), "R"),
		lateText(t, "late", ledgermessage.ReplyID("T1"), 0, "R"),
	)

	turn, ok := i.Turn("", "m")
	require.True(t, ok)
	assert.Equal(t, "T1", turn)
	assert.True(t, i.HasChunk("", "m", 0))
	assert.False(t, i.HasChunk("", "m", 1))
	last, ok := i.Last("T1")
	require.True(t, ok)
	assert.Equal(t, "late", last)
	assert.Equal(t, "R", i.Whole("", ledgermessage.ReplyID("T1")))
	assert.Empty(t, i.Whole("", "m"), "a message with no complete row holds no whole text")
}

func TestIndex_AScopedMessageIsNoMainMessage(t *testing.T) {
	scoped, err := ledgerrow.NewRow(ledgerrow.KindAssistantText, "T1", "A", ledgermessage.AssistantText{MessageID: "m", Text: "x"})
	require.NoError(t, err)
	i := index(scoped)

	assert.True(t, i.HasChunk("A", "m", 0))
	assert.False(t, i.HasChunk("", "m", 0))
	_, spoke := i.Last("T1")
	assert.False(t, spoke)
}

func TestIndex_ForgetDropsATurnsMessagesOnly(t *testing.T) {
	i := index(text(t, "T1", "m", 0, "A"), text(t, "T2", "n", 0, "B"))

	i.Forget("T1")

	assert.False(t, i.HasChunk("", "m", 0))
	_, spoke := i.Last("T1")
	assert.False(t, spoke)
	assert.True(t, i.HasChunk("", "n", 0))
}

func TestIndex_CloneIsIndependentOfTheOriginal(t *testing.T) {
	i := index(text(t, "T1", "m", 0, "A"))
	clone := i.Clone()

	i.Apply(text(t, "T1", "n", 0, "B"))

	assert.False(t, clone.HasChunk("", "n", 0))
}

func TestIndex_IgnoresUndecodableRows(t *testing.T) {
	i := index(ledgerrow.Row{Kind: ledgerrow.KindAssistantText, Body: []byte("{")})

	assert.False(t, i.HasChunk("", "", 0))
}
