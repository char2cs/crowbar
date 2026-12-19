package subagent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ASpawningCallStartsItsSubagentAndItsEndBindsIt(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("delegate")

	rows, _ := c.Mapped(mapfix.SpawnCall(model.HookToolPre, ""), mapfix.HooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindSubagent}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStart, SpawnToolID: "call-1", Title: "Read a.txt"},
		mapfix.BodyOf[ledger.SubagentBody](t, rows[1]))

	rows, _ = c.Mapped(mapfix.SpawnCall(model.HookToolPost, "A"), mapfix.HooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindSubagent}, mapfix.Kinds(rows))
	assert.Equal(t, "A", rows[1].Scope)
	assert.Equal(t, "A", mapfix.BodyOf[ledger.ToolCall](t, rows[0]).SpawnsScope)

	again, _ := c.Mapped(mapfix.SpawnCall(model.HookToolPost, "A"), mapfix.HooksSource())
	assert.Empty(t, again, "a retried end binds nothing twice")
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop}, mapfix.HooksSource())
	assert.True(t, c.St.Busy(), "the subagent runs past its turn")
	a, _ := c.St.SubagentOf("A")
	assert.Equal(t, turnID, a.TurnID)

	rows, _ = c.Mapped(model.CanonicalEvent{Kind: model.HookSubagentPost, Subagent: &model.SubagentEvent{
		ID: "A", Result: "alpha", Usage: &model.SubagentUsage{Tokens: 7},
	}}, mapfix.HooksSource())
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStop, Result: "alpha", Usage: &ledger.SubagentUsage{Tokens: 7}},
		mapfix.BodyOf[ledger.SubagentBody](t, rows[0]))
	assert.False(t, c.St.Busy())
}

func TestMap_ACallAddressingASubagentBindsNothing(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("delegate")
	wait := mapfix.ToolEvent(model.HookToolPost, "call-2", "wait")
	wait.Tool.Kind, wait.Tool.SpawnsScope, wait.Tool.AddressesScope = "meta", "A", "A"

	rows, _ := c.Mapped(wait, mapfix.HooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindToolCall}, mapfix.Kinds(rows))
	call := mapfix.BodyOf[ledger.ToolCall](t, rows[0])
	assert.Equal(t, "A", call.AddressesScope)
	assert.Empty(t, call.SpawnsScope)
}

func TestMap_ASpawnThatFailsBeforeItsBindFailsItsSubagent(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(mapfix.SpawnCall(model.HookToolPre, ""), mapfix.HooksSource())

	rows, _ := c.Mapped(mapfix.SpawnCall(model.HookToolFail, ""), mapfix.HooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindSubagent}, mapfix.Kinds(rows))
	gone, _ := c.St.SpawnedBy("call-1")
	assert.Equal(t, ledger.SubagentFailed, gone.Status)
}
