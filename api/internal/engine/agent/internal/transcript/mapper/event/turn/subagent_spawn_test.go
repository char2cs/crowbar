package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestMap_ASpawningCallStartsItsSubagentAndItsEndBindsIt(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("delegate")

	rows, _ := c.Mapped(SpawnCall(canonical.HookToolPre, ""), HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, ledger.KindSubagent}, Kinds(rows))
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStart, SpawnToolID: "call-1", Title: "Read a.txt"},
		BodyOf[ledger.SubagentBody](t, rows[1]))

	rows, _ = c.Mapped(SpawnCall(canonical.HookToolPost, "A"), HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, ledger.KindSubagent}, Kinds(rows))
	assert.Equal(t, "A", rows[1].Scope)
	assert.Equal(t, "A", BodyOf[session.ToolCall](t, rows[0]).SpawnsScope)

	again, _ := c.Mapped(SpawnCall(canonical.HookToolPost, "A"), HooksSource())
	assert.Empty(t, again, "a retried end binds nothing twice")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, HooksSource())
	assert.True(t, c.St.Busy(), "the subagent runs past its turn")
	a, _ := c.St.SubagentOf("A")
	assert.Equal(t, turnID, a.TurnID)

	rows, _ = c.Mapped(canonical.Event{Kind: canonical.HookSubagentPost, Subagent: &subagent.Event{
		ID: "A", Result: "alpha", Usage: &subagent.Usage{Tokens: 7},
	}}, HooksSource())
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStop, Result: "alpha", Usage: &ledger.SubagentUsage{Tokens: 7}},
		BodyOf[ledger.SubagentBody](t, rows[0]))
	assert.False(t, c.St.Busy())
}

func TestMap_ACallAddressingASubagentBindsNothing(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")
	wait := ToolEvent(canonical.HookToolPost, "call-2", "wait")
	wait.Tool.Kind, wait.Tool.SpawnsScope, wait.Tool.AddressesScope = "meta", "A", "A"

	rows, _ := c.Mapped(wait, HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall}, Kinds(rows))
	call := BodyOf[session.ToolCall](t, rows[0])
	assert.Equal(t, "A", call.AddressesScope)
	assert.Empty(t, call.SpawnsScope)
}

func TestMap_ASpawnThatFailsBeforeItsBindFailsItsSubagent(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(SpawnCall(canonical.HookToolPre, ""), HooksSource())

	rows, _ := c.Mapped(SpawnCall(canonical.HookToolFail, ""), HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, ledger.KindSubagent}, Kinds(rows))
	gone, _ := c.St.SpawnedBy("call-1")
	assert.Equal(t, ledger.SubagentFailed, gone.Status)
}
