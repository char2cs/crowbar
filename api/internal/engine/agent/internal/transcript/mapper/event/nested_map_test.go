package event_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ANestedConversationsFactsAreItsScopes(
	t *testing.T,
) {
	c, _ := mapfix.NestedChat(t)

	rows, _ := c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "ct1", "Bash"), mapfix.NestedSource())
	require.Len(t, rows, 1)
	assert.Equal(t, "child", rows[0].Scope)

	rows, fx := c.Mapped(mapfix.Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), mapfix.NestedSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindAsk}, mapfix.Kinds(rows), "an open scope's ask is waited on")
	assert.Equal(t, "child", rows[0].Scope)
	assert.NotEmpty(t, fx.HoldAsk)

	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt}, mapfix.NestedSource())
	assert.Empty(t, none, "its parent talking to it opens no turn")
}

func TestMap_ANestedConversationsEndIsItsStopWithItsReply(
	t *testing.T,
) {
	c, turnID := mapfix.NestedChat(t)

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "done"}, mapfix.NestedSource())

	require.Equal(t, []modelledger.Kind{ledger.KindSubagent}, mapfix.Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.SubagentBody{Phase: ledger.SubagentStop, Result: "done"}, mapfix.BodyOf[ledger.SubagentBody](t, rows[0]))
	_, running := c.St.RunningTurn()
	assert.True(t, running, "the chat's own turn runs on")

	rows, _ = c.Mapped(canonical.Event{Kind: canonical.HookTurnFailed}, mapfix.NestedSource())
	assert.Empty(t, rows, "it stops once")
}

func TestMap_ANestedEndOfAnUnknownScopeIsStillRecorded(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("delegate")

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "done"}, mapfix.NestedSource())

	require.Equal(t, []modelledger.Kind{ledger.KindAssistantText, ledger.KindSubagent}, mapfix.Kinds(rows))
	for _, r := range rows {
		assert.Equal(t, turnID, r.TurnID)
		assert.Equal(t, "child", r.Scope)
	}
}

func TestMap_ANestedAskAfterTheTurnClosedIsHeldOpen(
	t *testing.T,
) {
	c, _ := mapfix.NestedChat(t)
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "delegated"}, mapfix.HooksSource())

	rows, fx := c.Mapped(mapfix.Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), mapfix.NestedSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindAsk}, mapfix.Kinds(rows))
	assert.True(t, mapfix.BodyOf[session.Ask](t, rows[0]).Answerable)
	assert.NotEmpty(t, fx.HoldAsk)
}

func TestMap_ANestedEventItDoesNotRecordWritesNothing(
	t *testing.T,
) {
	c, _ := mapfix.NestedChat(t)

	rows, fx := c.Mapped(mapfix.Chunk("m1", "x"), mapfix.NestedSource())

	assert.Empty(t, rows)
	assert.Nil(t, fx.Live)
}
