package stop_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AFailureKeepsItsReasonAndItsReply(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, fx := c.Mapped(canonical.Event{
		Kind: canonical.HookTurnFailed, Message: "I could not",
		Failure: &turn.Failure{Reason: "usage_limit", Detail: "out of credit", Kind: "limit"},
	}, mapfix.HooksSource())

	require.Equal(t, []modelledger.Kind{ledger.KindAssistantText, modelledger.KindTurnFailed}, mapfix.Kinds(rows))
	assert.Equal(t, "I could not", mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Text)
	failed := mapfix.BodyOf[session.TurnFailed](t, rows[1])
	assert.Equal(t, "usage_limit", failed.Reason)
	assert.Equal(t, "out of credit", failed.Detail)
	assert.Equal(t, "limit", failed.Kind)
	assert.NotEmpty(t, fx.Ended)

	c2 := mapfix.LiveChatRows(t)
	c2.Typed("go")
	rows, _ = c2.Mapped(canonical.Event{Kind: canonical.HookTurnFailed, Message: "boom"}, mapfix.HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindTurnFailed}, mapfix.Kinds(rows), "with no detail, the message is the detail")
	assert.Equal(t, session.TurnFailed{Reason: ledger.ReasonTurnFailed, Detail: "boom"}, mapfix.BodyOf[session.TurnFailed](t, rows[0]))
}

func TestMap_AFailureWithNothingRunningSettlesTheCarriedPrompts(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(mapfix.CrowbarPrompt(t, "req-2", "hello", prompt.DeliveryRestart))
	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnFailed, TurnID: "p-1", Message: "401"}, mapfix.HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindTurnFailed, ledger.KindPromptSettled}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.ReasonTurnFailed, mapfix.BodyOf[ledger.PromptSettled](t, rows[1]).Reason)

	late := mapfix.LiveChatRows(t)
	late.Typed("go")
	late.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, mapfix.HooksSource())
	late.Commit(mapfix.CrowbarPrompt(t, "req-3", "next", prompt.DeliveryRestart))
	rows, _ = late.Mapped(canonical.Event{Kind: canonical.HookTurnFailed, Message: "late"}, mapfix.HooksSource())
	assert.Equal(t, []modelledger.Kind{modelledger.KindTurnFailed}, mapfix.Kinds(rows))
}
