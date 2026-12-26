package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
)

func TestMap_ASubagentsPhasesAreRecordedOnce(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	start := canonical.Event{
		Kind:     canonical.HookSubagentPre,
		Subagent: &subagent.Event{ID: "A", AgentType: "explorer"},
	}
	stop := canonical.Event{Kind: canonical.HookSubagentPost, Subagent: &subagent.Event{ID: "A"}}

	rows, _ := c.Mapped(start, HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, ledgersubagent.Body{Phase: ledgersubagent.Start, Type: "explorer"}, BodyOf[ledgersubagent.Body](t, rows[0]))
	again, _ := c.Mapped(start, HooksSource())
	assert.Empty(t, again)
	rows, _ = c.Mapped(stop, HooksSource())
	assert.Equal(t, ledgersubagent.Stop, BodyOf[ledgersubagent.Body](t, rows[0]).Phase)
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookSubagentPre}, HooksSource())
	assert.Empty(t, none)
}

func TestMap_AStopOfAnUntypedUnknownSubagentIsInternal(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	rows, _, err := mapper.Map(c.St, canonical.Event{
		Kind: canonical.HookSubagentPost, Subagent: &subagent.Event{ID: "housekeeping"},
	}, HooksSource(), ingest.Refs{})
	require.NoError(t, err)
	assert.Empty(t, rows)

	rows, _ = c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentPost, Subagent: &subagent.Event{ID: "B", AgentType: "explorer"},
	}, HooksSource())
	assert.Equal(t, []modelledger.Kind{ledgerrow.KindSubagent, ledgerrow.KindSubagent}, Kinds(rows), "a typed one is started and stopped")
}

func TestMap_AStartOfAnEndedSubagentResumesIt(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")
	start := canonical.Event{Kind: canonical.HookSubagentPre, Subagent: &subagent.Event{ID: "A"}}
	c.Mapped(start, HooksSource())
	again, _ := c.Mapped(start, HooksSource())
	require.Empty(t, again, "it runs already")
	child := HooksSource()
	child.Scope = "A"
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "pong"}, child)
	require.False(t, c.St.ScopeOpen("A"))

	rows, _ := c.Mapped(start, HooksSource())

	require.Equal(t, []modelledger.Kind{ledgerrow.KindAssistantText, ledgerrow.KindSubagent}, Kinds(rows))
	assert.Equal(t, "pong", BodyOf[ledgermessage.AssistantText](t, rows[0]).Text, "its last run's reply stays in its scope")
	assert.Equal(t, "A", rows[0].Scope)
	assert.Equal(t, ledgersubagent.Resume, BodyOf[ledgersubagent.Body](t, rows[1]).Phase)
	assert.True(t, c.St.ScopeOpen("A"), "its next run's frames are its own")
}

func TestMap_AHandBackOpensAProviderTurnWithNoUserMessage(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentPre, Subagent: &subagent.Event{ID: "A", AgentType: "explorer"},
	}, HooksSource())
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, HooksSource())

	rows, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentResult, TurnID: "pt-2", Subagent: &subagent.Event{ID: "A", Result: "alpha"},
	}, HooksSource())

	require.Equal(t, []modelledger.Kind{ledgerrow.KindSubagent, modelledger.KindTurnStarted}, Kinds(rows))
	assert.Equal(t, ledgersubagent.Result, BodyOf[ledgersubagent.Body](t, rows[0]).Phase)
	assert.Equal(t, "pt-2", BodyOf[session.TurnStarted](t, rows[1]).ProviderTurnID)
	turn, running := c.St.RunningTurn()
	require.True(t, running, "the parent answers the hand-back in a turn of its own")
	assert.Equal(t, rows[1].TurnID, turn.ID)
	a, _ := c.St.SubagentOf("A")
	assert.Equal(t, ledgersubagent.Done, a.Status)

	again, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentResult, TurnID: "pt-2", Subagent: &subagent.Event{ID: "A", Result: "alpha"},
	}, HooksSource())
	assert.Empty(t, again, "a retried hand-back records nothing twice")
}

func TestMap_AHandBackOfAnUnknownSubagentStartsIt(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, HooksSource())

	rows, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentResult, TurnID: "pt-2", Subagent: &subagent.Event{ID: "Z", Result: "late"},
	}, HooksSource())

	require.Equal(t, []modelledger.Kind{ledgerrow.KindSubagent, ledgerrow.KindSubagent, modelledger.KindTurnStarted}, Kinds(rows))
	z, _ := c.St.SubagentOf("Z")
	assert.Equal(t, "late", z.Result)
}

func TestSubagentScope_ASpawningCallNamesTheScopeItSpawnsAndAnyOtherCallTheOneItAddresses(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		kind      string
		spawns    string
		addresses string
		wantSpawn string
		wantAddr  string
	}{
		"a spawning call":     {ledgertool.KindSubagent, "A", "B", "A", ""},
		"an addressing call":  {"execute", "A", "B", "", "B"},
		"a call with neither": {"read", "", "", "", ""},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			call := StartedTool(t, &tool.Event{
				ID: "t1", Kind: tc.kind, SpawnsScope: tc.spawns, AddressesScope: tc.addresses,
			})

			assert.Equal(t, tc.wantSpawn, call.SpawnsScope)
			assert.Equal(t, tc.wantAddr, call.AddressesScope)
		})
	}
}

func TestMap_ASpawningCallStartsItsSubagentAndItsEndBindsIt(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("delegate")

	rows, _ := c.Mapped(SpawnCall(canonical.HookToolPre, ""), HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, ledgerrow.KindSubagent}, Kinds(rows))
	assert.Equal(t, ledgersubagent.Body{Phase: ledgersubagent.Start, SpawnToolID: "call-1", Title: "Read a.txt"},
		BodyOf[ledgersubagent.Body](t, rows[1]))

	rows, _ = c.Mapped(SpawnCall(canonical.HookToolPost, "A"), HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, ledgerrow.KindSubagent}, Kinds(rows))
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
	assert.Equal(t, ledgersubagent.Body{Phase: ledgersubagent.Stop, Result: "alpha", Usage: &ledgersubagent.Usage{Tokens: 7}},
		BodyOf[ledgersubagent.Body](t, rows[0]))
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

	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, ledgerrow.KindSubagent}, Kinds(rows))
	gone, _ := c.St.SpawnedBy("call-1")
	assert.Equal(t, ledgersubagent.Failed, gone.Status)
}
