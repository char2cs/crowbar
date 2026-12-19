package subagent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AHandBackOpensAProviderTurnWithNoUserMessage(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(model.CanonicalEvent{
		Kind: model.HookSubagentPre, Subagent: &model.SubagentEvent{ID: "A", AgentType: "explorer"},
	}, mapfix.HooksSource())
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop}, mapfix.HooksSource())

	rows, _ := c.Mapped(model.CanonicalEvent{
		Kind: model.HookSubagentResult, TurnID: "pt-2", Subagent: &model.SubagentEvent{ID: "A", Result: "alpha"},
	}, mapfix.HooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindSubagent, ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.SubagentResult, mapfix.BodyOf[ledger.SubagentBody](t, rows[0]).Phase)
	assert.Equal(t, "pt-2", mapfix.BodyOf[ledger.TurnStarted](t, rows[1]).ProviderTurnID)
	turn, running := c.St.RunningTurn()
	require.True(t, running, "the parent answers the hand-back in a turn of its own")
	assert.Equal(t, rows[1].TurnID, turn.ID)
	a, _ := c.St.SubagentOf("A")
	assert.Equal(t, ledger.SubagentDone, a.Status)

	again, _ := c.Mapped(model.CanonicalEvent{
		Kind: model.HookSubagentResult, TurnID: "pt-2", Subagent: &model.SubagentEvent{ID: "A", Result: "alpha"},
	}, mapfix.HooksSource())
	assert.Empty(t, again, "a retried hand-back records nothing twice")
}

func TestMap_AHandBackOfAnUnknownSubagentStartsIt(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop}, mapfix.HooksSource())

	rows, _ := c.Mapped(model.CanonicalEvent{
		Kind: model.HookSubagentResult, TurnID: "pt-2", Subagent: &model.SubagentEvent{ID: "Z", Result: "late"},
	}, mapfix.HooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindSubagent, ledger.KindSubagent, ledger.KindTurnStarted}, mapfix.Kinds(rows))
	z, _ := c.St.SubagentOf("Z")
	assert.Equal(t, "late", z.Result)
}
