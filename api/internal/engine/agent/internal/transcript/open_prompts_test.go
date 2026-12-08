package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestRegression_OpenProviderTurn_QueuedPromptsTheCLIJoinsIntoOneAreEachDelivered(
	t *testing.T,
) {
	c := liveChatRows(t)
	ids := queued(c, "Say CHERRY.", "Then say MELON.", "Then say PEACH.")

	rows, _ := c.mapped(received("Say CHERRY.Then say MELON.Then say PEACH.", "pt-9"))

	require.Equal(t, ledger.KindTurnStarted, rows[0].Kind, "no second copy of the words")
	assert.Equal(t, ids[0], bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledger.ReasonJoinedTurn, ids[2]: ledger.ReasonJoinedTurn}, settledOf(t, rows))
	assert.Empty(t, c.st.PendingPrompts())
	for _, id := range ids[1:] {
		p, _ := c.st.Receipt(id)
		assert.True(t, p.Consumed, id)
	}
}

func TestOpenProviderTurn_AJoinedReceiptTakesOnlyThePromptsItHolds(
	t *testing.T,
) {
	c := liveChatRows(t)
	ids := queued(c, "Say A.", "Then B.", "Then C.")

	rows, _ := c.mapped(received("Say A.\nThen B.", "pt-9"))

	assert.Equal(t, ids[0], bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledger.ReasonJoinedTurn}, settledOf(t, rows))
	pending := c.st.PendingPrompts()
	require.Len(t, pending, 1, "the last still waits for its own receipt")
	assert.Equal(t, ids[2], pending[0].RequestID)
}

func TestOpenProviderTurn_AJoinedReceiptDuringATurnHandsEachPromptOver(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("count")
	ids := queued(c, "Then MANGO.", "Then KIWI.")

	rows, _ := c.mapped(received("Then MANGO.Then KIWI.", "pt-1"))

	assert.Equal(t, map[string]string{ids[0]: ledger.ReasonJoinedTurn, ids[1]: ledger.ReasonJoinedTurn}, settledOf(t, rows))
	assert.Empty(t, c.st.PendingPrompts())
}
