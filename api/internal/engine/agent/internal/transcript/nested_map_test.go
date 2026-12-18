package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

func TestMap_ANestedConversationsFactsAreItsScopes(
	t *testing.T,
) {
	c, _ := nestedChat(t)

	rows, _ := c.mapped(toolEvent(hook.ToolPre, "ct1", "Bash"), nestedSource())
	require.Len(t, rows, 1)
	assert.Equal(t, "child", rows[0].Scope)

	rows, fx := c.mapped(permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), nestedSource())
	require.Equal(t, []ledger.Kind{ledger.KindAsk}, kinds(rows), "an open scope's ask is waited on")
	assert.Equal(t, "child", rows[0].Scope)
	assert.NotEmpty(t, fx.HoldAsk)

	none, _ := c.mapped(canonical.Event{Kind: hook.UserPrompt}, nestedSource())
	assert.Empty(t, none, "its parent talking to it opens no turn")
}

func TestMap_ANestedConversationsEndIsItsStopWithItsReply(
	t *testing.T,
) {
	c, turnID := nestedChat(t)

	rows, _ := c.mapped(canonical.Event{Kind: hook.TurnStop, Message: "done"}, nestedSource())

	require.Equal(t, []ledger.Kind{ledger.KindSubagent}, kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStop, Result: "done"}, bodyOf[ledger.SubagentBody](t, rows[0]))
	_, running := c.st.RunningTurn()
	assert.True(t, running, "the chat's own turn runs on")

	rows, _ = c.mapped(canonical.Event{Kind: hook.TurnFailed}, nestedSource())
	assert.Empty(t, rows, "it stops once")
}

func TestMap_ANestedEndOfAnUnknownScopeIsStillRecorded(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("delegate")

	rows, _ := c.mapped(canonical.Event{Kind: hook.TurnStop, Message: "done"}, nestedSource())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindSubagent}, kinds(rows))
	for _, r := range rows {
		assert.Equal(t, turnID, r.TurnID)
		assert.Equal(t, "child", r.Scope)
	}
}

func TestMap_ANestedAskAfterTheTurnClosedIsHeldOpen(
	t *testing.T,
) {
	c, _ := nestedChat(t)
	c.mapped(canonical.Event{Kind: hook.TurnStop, Message: "delegated"}, hooksSource())

	rows, fx := c.mapped(permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), nestedSource())

	require.Equal(t, []ledger.Kind{ledger.KindAsk}, kinds(rows))
	assert.True(t, bodyOf[ledger.Ask](t, rows[0]).Answerable)
	assert.NotEmpty(t, fx.HoldAsk)
}

func TestMap_ANestedEventItDoesNotRecordWritesNothing(
	t *testing.T,
) {
	c, _ := nestedChat(t)

	rows, fx := c.mapped(chunk("m1", "x"), nestedSource())

	assert.Empty(t, rows)
	assert.Nil(t, fx.Live)
}
