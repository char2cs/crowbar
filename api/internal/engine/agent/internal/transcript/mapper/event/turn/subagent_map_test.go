package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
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
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStart, Type: "explorer"}, BodyOf[ledger.SubagentBody](t, rows[0]))
	again, _ := c.Mapped(start, HooksSource())
	assert.Empty(t, again)
	rows, _ = c.Mapped(stop, HooksSource())
	assert.Equal(t, ledger.SubagentStop, BodyOf[ledger.SubagentBody](t, rows[0]).Phase)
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
	assert.Equal(t, []modelledger.Kind{ledger.KindSubagent, ledger.KindSubagent}, Kinds(rows), "a typed one is started and stopped")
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

	require.Equal(t, []modelledger.Kind{ledger.KindAssistantText, ledger.KindSubagent}, Kinds(rows))
	assert.Equal(t, "pong", BodyOf[ledger.AssistantText](t, rows[0]).Text, "its last run's reply stays in its scope")
	assert.Equal(t, "A", rows[0].Scope)
	assert.Equal(t, ledger.SubagentResume, BodyOf[ledger.SubagentBody](t, rows[1]).Phase)
	assert.True(t, c.St.ScopeOpen("A"), "its next run's frames are its own")
}
