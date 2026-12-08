package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestMap_ASpawningCallStartsItsSubagentAndItsEndBindsIt(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("delegate")

	rows, _ := c.mapped(spawnCall(model.HookToolPre, ""), hooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindSubagent}, kinds(rows))
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStart, SpawnToolID: "call-1", Title: "Read a.txt"},
		bodyOf[ledger.SubagentBody](t, rows[1]))

	rows, _ = c.mapped(spawnCall(model.HookToolPost, "A"), hooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindSubagent}, kinds(rows))
	assert.Equal(t, "A", rows[1].Scope)
	assert.Equal(t, "A", bodyOf[ledger.ToolCall](t, rows[0]).SpawnsScope)

	again, _ := c.mapped(spawnCall(model.HookToolPost, "A"), hooksSource())
	assert.Empty(t, again, "a retried end binds nothing twice")
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop}, hooksSource())
	assert.True(t, c.st.Busy(), "the subagent runs past its turn")
	a, _ := c.st.SubagentOf("A")
	assert.Equal(t, turnID, a.TurnID)

	rows, _ = c.mapped(model.CanonicalEvent{Kind: model.HookSubagentPost, Subagent: &model.SubagentEvent{
		ID: "A", Result: "alpha", Usage: &model.SubagentUsage{Tokens: 7},
	}}, hooksSource())
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStop, Result: "alpha", Usage: &ledger.SubagentUsage{Tokens: 7}},
		bodyOf[ledger.SubagentBody](t, rows[0]))
	assert.False(t, c.st.Busy())
}

func TestMap_ACallAddressingASubagentBindsNothing(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("delegate")
	wait := toolEvent(model.HookToolPost, "call-2", "wait")
	wait.Tool.Kind, wait.Tool.SpawnsScope, wait.Tool.AddressesScope = "meta", "A", "A"

	rows, _ := c.mapped(wait, hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindToolCall}, kinds(rows))
	call := bodyOf[ledger.ToolCall](t, rows[0])
	assert.Equal(t, "A", call.AddressesScope)
	assert.Empty(t, call.SpawnsScope)
}

func TestMap_ASpawnThatFailsBeforeItsBindFailsItsSubagent(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("delegate")
	c.mapped(spawnCall(model.HookToolPre, ""), hooksSource())

	rows, _ := c.mapped(spawnCall(model.HookToolFail, ""), hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindSubagent}, kinds(rows))
	gone, _ := c.st.SpawnedBy("call-1")
	assert.Equal(t, ledger.SubagentFailed, gone.Status)
}
