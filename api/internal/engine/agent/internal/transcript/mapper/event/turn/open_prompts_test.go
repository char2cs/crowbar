package turn_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestRegression_OpenProviderTurn_QueuedPromptsTheCLIJoinsIntoOneAreEachDelivered(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	ids := mapfix.Queued(c, "Say CHERRY.", "Then say MELON.", "Then say PEACH.")

	rows, _ := c.Mapped(mapfix.Received("Say CHERRY.Then say MELON.Then say PEACH.", "pt-9"))

	require.Equal(t, modelledger.KindTurnStarted, rows[0].Kind, "no second copy of the words")
	assert.Equal(t, ids[0], mapfix.BodyOf[session.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledger.ReasonJoinedTurn, ids[2]: ledger.ReasonJoinedTurn}, mapfix.SettledOf(t, rows))
	assert.Empty(t, c.St.PendingPrompts())
	for _, id := range ids[1:] {
		p, _ := c.St.Receipt(id)
		assert.True(t, p.Consumed, id)
	}
}

func TestOpenProviderTurn_AJoinedReceiptTakesOnlyThePromptsItHolds(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	ids := mapfix.Queued(c, "Say A.", "Then B.", "Then C.")

	rows, _ := c.Mapped(mapfix.Received("Say A.\nThen B.", "pt-9"))

	assert.Equal(t, ids[0], mapfix.BodyOf[session.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledger.ReasonJoinedTurn}, mapfix.SettledOf(t, rows))
	pending := c.St.PendingPrompts()
	require.Len(t, pending, 1, "the last still waits for its own receipt")
	assert.Equal(t, ids[2], pending[0].RequestID)
}

func TestOpenProviderTurn_AJoinedReceiptDuringATurnHandsEachPromptOver(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("count")
	ids := mapfix.Queued(c, "Then MANGO.", "Then KIWI.")

	rows, _ := c.Mapped(mapfix.Received("Then MANGO.Then KIWI.", "pt-1"))

	assert.Equal(t, map[string]string{ids[0]: ledger.ReasonJoinedTurn, ids[1]: ledger.ReasonJoinedTurn}, mapfix.SettledOf(t, rows))
	assert.Empty(t, c.St.PendingPrompts())
}
