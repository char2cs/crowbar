package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestMap_ASubagentsPhasesAreRecordedOnce(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	start := model.CanonicalEvent{
		Kind:     model.HookSubagentPre,
		Subagent: &model.SubagentEvent{ID: "A", AgentType: "explorer"},
	}
	stop := model.CanonicalEvent{Kind: model.HookSubagentPost, Subagent: &model.SubagentEvent{ID: "A"}}

	rows, _ := c.mapped(start, hooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStart, Type: "explorer"}, bodyOf[ledger.SubagentBody](t, rows[0]))
	again, _ := c.mapped(start, hooksSource())
	assert.Empty(t, again)
	rows, _ = c.mapped(stop, hooksSource())
	assert.Equal(t, ledger.SubagentStop, bodyOf[ledger.SubagentBody](t, rows[0]).Phase)
	none, _ := c.mapped(model.CanonicalEvent{Kind: model.HookSubagentPre}, hooksSource())
	assert.Empty(t, none)
}

func TestMap_AStopOfAnUntypedUnknownSubagentIsInternal(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")

	rows, _, err := transcript.Map(c.st, model.CanonicalEvent{
		Kind: model.HookSubagentPost, Subagent: &model.SubagentEvent{ID: "housekeeping"},
	}, hooksSource(), transcript.PayloadRefs{})
	require.NoError(t, err)
	assert.Empty(t, rows)

	rows, _ = c.mapped(model.CanonicalEvent{
		Kind: model.HookSubagentPost, Subagent: &model.SubagentEvent{ID: "B", AgentType: "explorer"},
	}, hooksSource())
	assert.Equal(t, []ledger.Kind{ledger.KindSubagent, ledger.KindSubagent}, kinds(rows), "a typed one is started and stopped")
}

func TestMap_AStartOfAnEndedSubagentResumesIt(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("delegate")
	start := model.CanonicalEvent{Kind: model.HookSubagentPre, Subagent: &model.SubagentEvent{ID: "A"}}
	c.mapped(start, hooksSource())
	again, _ := c.mapped(start, hooksSource())
	require.Empty(t, again, "it runs already")
	child := hooksSource()
	child.Scope = "A"
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, Message: "pong"}, child)
	require.False(t, c.st.ScopeOpen("A"))

	rows, _ := c.mapped(start, hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindSubagent}, kinds(rows))
	assert.Equal(t, "pong", bodyOf[ledger.AssistantText](t, rows[0]).Text, "its last run's reply stays in its scope")
	assert.Equal(t, "A", rows[0].Scope)
	assert.Equal(t, ledger.SubagentResume, bodyOf[ledger.SubagentBody](t, rows[1]).Phase)
	assert.True(t, c.st.ScopeOpen("A"), "its next run's frames are its own")
}
