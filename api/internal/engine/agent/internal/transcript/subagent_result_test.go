package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
)

func TestMap_AHandBackOpensAProviderTurnWithNoUserMessage(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("delegate")
	c.mapped(canonical.Event{
		Kind: hook.SubagentPre, Subagent: &subagent.Event{ID: "A", AgentType: "explorer"},
	}, hooksSource())
	c.mapped(canonical.Event{Kind: hook.TurnStop}, hooksSource())

	rows, _ := c.mapped(canonical.Event{
		Kind: hook.SubagentResult, TurnID: "pt-2", Subagent: &subagent.Event{ID: "A", Result: "alpha"},
	}, hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindSubagent, ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, ledger.SubagentResult, bodyOf[ledger.SubagentBody](t, rows[0]).Phase)
	assert.Equal(t, "pt-2", bodyOf[ledger.TurnStarted](t, rows[1]).ProviderTurnID)
	turn, running := c.st.RunningTurn()
	require.True(t, running, "the parent answers the hand-back in a turn of its own")
	assert.Equal(t, rows[1].TurnID, turn.ID)
	a, _ := c.st.SubagentOf("A")
	assert.Equal(t, ledger.SubagentDone, a.Status)

	again, _ := c.mapped(canonical.Event{
		Kind: hook.SubagentResult, TurnID: "pt-2", Subagent: &subagent.Event{ID: "A", Result: "alpha"},
	}, hooksSource())
	assert.Empty(t, again, "a retried hand-back records nothing twice")
}

func TestMap_AHandBackOfAnUnknownSubagentStartsIt(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	c.mapped(canonical.Event{Kind: hook.TurnStop}, hooksSource())

	rows, _ := c.mapped(canonical.Event{
		Kind: hook.SubagentResult, TurnID: "pt-2", Subagent: &subagent.Event{ID: "Z", Result: "late"},
	}, hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindSubagent, ledger.KindSubagent, ledger.KindTurnStarted}, kinds(rows))
	z, _ := c.st.SubagentOf("Z")
	assert.Equal(t, "late", z.Result)
}
