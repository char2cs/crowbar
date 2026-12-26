package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestMap_ANestedConversationsFactsAreItsScopes(
	t *testing.T,
) {
	c, _ := NestedChat(t)

	rows, _ := c.Mapped(ToolEvent(canonical.HookToolPre, "ct1", "Bash"), NestedSource())
	require.Len(t, rows, 1)
	assert.Equal(t, "child", rows[0].Scope)

	rows, fx := c.Mapped(Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), NestedSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindAsk}, Kinds(rows), "an open scope's ask is waited on")
	assert.Equal(t, "child", rows[0].Scope)
	assert.NotEmpty(t, fx.HoldAsk)

	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt}, NestedSource())
	assert.Empty(t, none, "its parent talking to it opens no turn")
}

func TestMap_ANestedConversationsEndIsItsStopWithItsReply(
	t *testing.T,
) {
	c, turnID := NestedChat(t)

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "done"}, NestedSource())

	require.Equal(t, []modelledger.Kind{ledgerrow.KindSubagent}, Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledgersubagent.Body{Phase: ledgersubagent.Stop, Result: "done"}, BodyOf[ledgersubagent.Body](t, rows[0]))
	_, running := c.St.RunningTurn()
	assert.True(t, running, "the chat's own turn runs on")

	rows, _ = c.Mapped(canonical.Event{Kind: canonical.HookTurnFailed}, NestedSource())
	assert.Empty(t, rows, "it stops once")
}

func TestMap_ANestedEndOfAnUnknownScopeIsStillRecorded(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("delegate")

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "done"}, NestedSource())

	require.Equal(t, []modelledger.Kind{ledgerrow.KindAssistantText, ledgerrow.KindSubagent}, Kinds(rows))
	for _, r := range rows {
		assert.Equal(t, turnID, r.TurnID)
		assert.Equal(t, "child", r.Scope)
	}
}

func TestMap_ANestedAskAfterTheTurnClosedIsHeldOpen(
	t *testing.T,
) {
	c, _ := NestedChat(t)
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "delegated"}, HooksSource())

	rows, fx := c.Mapped(Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), NestedSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindAsk}, Kinds(rows))
	assert.True(t, BodyOf[session.Ask](t, rows[0]).Answerable)
	assert.NotEmpty(t, fx.HoldAsk)
}

func TestMap_ANestedEventItDoesNotRecordWritesNothing(
	t *testing.T,
) {
	c, _ := NestedChat(t)

	rows, fx := c.Mapped(Chunk("m1", "x"), NestedSource())

	assert.Empty(t, rows)
	assert.Nil(t, fx.Live)
}
