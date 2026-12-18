package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/turn"
)

func TestMap_AFailureKeepsItsReasonAndItsReply(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")

	rows, fx := c.mapped(canonical.Event{
		Kind: hook.TurnFailed, Message: "I could not",
		Failure: &turn.Failure{Reason: "usage_limit", Detail: "out of credit", Kind: "limit"},
	}, hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindTurnFailed}, kinds(rows))
	assert.Equal(t, "I could not", bodyOf[ledger.AssistantText](t, rows[0]).Text)
	failed := bodyOf[ledger.TurnFailed](t, rows[1])
	assert.Equal(t, "usage_limit", failed.Reason)
	assert.Equal(t, "out of credit", failed.Detail)
	assert.Equal(t, "limit", failed.Kind)
	assert.NotEmpty(t, fx.Ended)

	c2 := liveChatRows(t)
	c2.typed("go")
	rows, _ = c2.mapped(canonical.Event{Kind: hook.TurnFailed, Message: "boom"}, hooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindTurnFailed}, kinds(rows), "with no detail, the message is the detail")
	assert.Equal(t, ledger.TurnFailed{Reason: ledger.ReasonTurnFailed, Detail: "boom"}, bodyOf[ledger.TurnFailed](t, rows[0]))
}

func TestMap_AFailureWithNothingRunningSettlesTheCarriedPrompts(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.commit(crowbarPrompt(t, "req-2", "hello", ledger.DeliveryRestart))
	rows, _ := c.mapped(canonical.Event{Kind: hook.TurnFailed, TurnID: "p-1", Message: "401"}, hooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindTurnFailed, ledger.KindPromptSettled}, kinds(rows))
	assert.Equal(t, ledger.ReasonTurnFailed, bodyOf[ledger.PromptSettled](t, rows[1]).Reason)

	late := liveChatRows(t)
	late.typed("go")
	late.mapped(canonical.Event{Kind: hook.TurnStop}, hooksSource())
	late.commit(crowbarPrompt(t, "req-3", "next", ledger.DeliveryRestart))
	rows, _ = late.mapped(canonical.Event{Kind: hook.TurnFailed, Message: "late"}, hooksSource())
	assert.Equal(t, []ledger.Kind{ledger.KindTurnFailed}, kinds(rows))
}
