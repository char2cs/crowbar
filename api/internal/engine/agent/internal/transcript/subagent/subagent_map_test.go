package subagent_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
)

func TestMap_ASubagentsPhasesAreRecordedOnce(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	start := canonical.Event{
		Kind:     canonical.HookSubagentPre,
		Subagent: &subagent.Event{ID: "A", AgentType: "explorer"},
	}
	stop := canonical.Event{Kind: canonical.HookSubagentPost, Subagent: &subagent.Event{ID: "A"}}

	rows, _ := c.Mapped(start, mapfix.HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStart, Type: "explorer"}, mapfix.BodyOf[ledger.SubagentBody](t, rows[0]))
	again, _ := c.Mapped(start, mapfix.HooksSource())
	assert.Empty(t, again)
	rows, _ = c.Mapped(stop, mapfix.HooksSource())
	assert.Equal(t, ledger.SubagentStop, mapfix.BodyOf[ledger.SubagentBody](t, rows[0]).Phase)
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookSubagentPre}, mapfix.HooksSource())
	assert.Empty(t, none)
}

func TestMap_AStopOfAnUntypedUnknownSubagentIsInternal(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, _, err := transcript.Map(c.St, canonical.Event{
		Kind: canonical.HookSubagentPost, Subagent: &subagent.Event{ID: "housekeeping"},
	}, mapfix.HooksSource(), payload.Refs{})
	require.NoError(t, err)
	assert.Empty(t, rows)

	rows, _ = c.Mapped(canonical.Event{
		Kind: canonical.HookSubagentPost, Subagent: &subagent.Event{ID: "B", AgentType: "explorer"},
	}, mapfix.HooksSource())
	assert.Equal(t, []modelledger.Kind{ledger.KindSubagent, ledger.KindSubagent}, mapfix.Kinds(rows), "a typed one is started and stopped")
}

func TestMap_AStartOfAnEndedSubagentResumesIt(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("delegate")
	start := canonical.Event{Kind: canonical.HookSubagentPre, Subagent: &subagent.Event{ID: "A"}}
	c.Mapped(start, mapfix.HooksSource())
	again, _ := c.Mapped(start, mapfix.HooksSource())
	require.Empty(t, again, "it runs already")
	child := mapfix.HooksSource()
	child.Scope = "A"
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "pong"}, child)
	require.False(t, c.St.ScopeOpen("A"))

	rows, _ := c.Mapped(start, mapfix.HooksSource())

	require.Equal(t, []modelledger.Kind{ledger.KindAssistantText, ledger.KindSubagent}, mapfix.Kinds(rows))
	assert.Equal(t, "pong", mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Text, "its last run's reply stays in its scope")
	assert.Equal(t, "A", rows[0].Scope)
	assert.Equal(t, ledger.SubagentResume, mapfix.BodyOf[ledger.SubagentBody](t, rows[1]).Phase)
	assert.True(t, c.St.ScopeOpen("A"), "its next run's frames are its own")
}
