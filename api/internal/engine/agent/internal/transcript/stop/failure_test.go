package stop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AFailureKeepsItsReasonAndItsReply(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, fx := c.Mapped(model.CanonicalEvent{
		Kind: model.HookTurnFailed, Message: "I could not",
		Failure: &model.TurnFailure{Reason: "usage_limit", Detail: "out of credit", Kind: "limit"},
	}, mapfix.HooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindTurnFailed}, mapfix.Kinds(rows))
	assert.Equal(t, "I could not", mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Text)
	failed := mapfix.BodyOf[ledger.TurnFailed](t, rows[1])
	assert.Equal(t, "usage_limit", failed.Reason)
	assert.Equal(t, "out of credit", failed.Detail)
	assert.Equal(t, "limit", failed.Kind)
	assert.NotEmpty(t, fx.Ended)

	c2 := mapfix.LiveChatRows(t)
	c2.Typed("go")
	rows, _ = c2.Mapped(model.CanonicalEvent{Kind: model.HookTurnFailed, Message: "boom"}, mapfix.HooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindTurnFailed}, mapfix.Kinds(rows), "with no detail, the message is the detail")
	assert.Equal(t, ledger.TurnFailed{Reason: ledger.ReasonTurnFailed, Detail: "boom"}, mapfix.BodyOf[ledger.TurnFailed](t, rows[0]))
}

func TestMap_AFailureWithNothingRunningSettlesTheCarriedPrompts(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(mapfix.CrowbarPrompt(t, "req-2", "hello", ledger.DeliveryRestart))
	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookTurnFailed, TurnID: "p-1", Message: "401"}, mapfix.HooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindTurnFailed, ledger.KindPromptSettled}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.ReasonTurnFailed, mapfix.BodyOf[ledger.PromptSettled](t, rows[1]).Reason)

	late := mapfix.LiveChatRows(t)
	late.Typed("go")
	late.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop}, mapfix.HooksSource())
	late.Commit(mapfix.CrowbarPrompt(t, "req-3", "next", ledger.DeliveryRestart))
	rows, _ = late.Mapped(model.CanonicalEvent{Kind: model.HookTurnFailed, Message: "late"}, mapfix.HooksSource())
	assert.Equal(t, []ledger.Kind{ledger.KindTurnFailed}, mapfix.Kinds(rows))
}
