package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestMap_UnsequencedDeltaWritesNoRow(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")

	rows, fx := c.mapped(delta(hook.MessageDelta, "m1", "hel"), hooksSource())

	assert.Empty(t, rows)
	require.NotNil(t, fx.Live)
	assert.Equal(t, transcript.RowDraftDelta{TurnID: turnID, ID: "m1", Text: "hel"}, *fx.Live)
}

func TestMap_TheOtherStreamsAreOnlyShown(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")

	for name, tc := range map[string]struct {
		ev       canonical.Event
		kind, id string
		replace  bool
	}{
		"reasoning":   {delta(hook.ReasoningDelta, "r1", "hm"), transcript.KindReasoning, "r1", false},
		"tool output": {delta(hook.ToolOutputDelta, "t1", "out"), transcript.KindToolOutput, "t1", false},
		"diff":        {delta(hook.DiffUpdate, "", "+x"), transcript.KindDiff, "pt-9", true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			tc.ev.Delta.TurnID = "pt-9"
			rows, fx := c.mapped(tc.ev, hooksSource())
			assert.Empty(t, rows)
			require.NotNil(t, fx.Live)
			assert.Equal(t, tc.kind, fx.Live.Kind)
			assert.Equal(t, tc.id, fx.Live.ID)
			assert.Equal(t, tc.replace, fx.Live.Replace)
		})
	}

	for _, ev := range []canonical.Event{
		{Kind: hook.MessageDelta},
		delta(hook.MessageDelta, "", "no block"),
		delta(hook.ReasoningDelta, "r1", ""),
	} {
		rows, fx := c.mapped(ev, hooksSource())
		assert.Empty(t, rows)
		assert.Nil(t, fx.Live)
	}
}

func TestMap_ANumberedChunkIsRecordedOnce(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	chunk := chunk("m1", "hel")

	rows, fx := c.mapped(chunk, hooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	require.NotNil(t, fx.Live)
	assert.True(t, fx.Live.Numbered)

	again, _ := c.mapped(chunk, hooksSource())
	assert.Empty(t, again, "a retried chunk is recorded once")
}

func TestMap_AChunkAfterTheTurnEndedJoinsItsReply(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	inA := &subagent.Event{ID: "A"}
	c.mapped(canonical.Event{Kind: hook.SubagentPre, Subagent: inA}, hooksSource())
	c.mapped(canonical.Event{Kind: hook.TurnStop, Message: "the answer"}, hooksSource())

	rows, _ := c.mapped(finalChunk(hook.MessageDelta, "m1", "the answer"), hooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, ledger.ReplyID(turnID), bodyOf[ledger.AssistantText](t, rows[0]).Reply)
	sub := finalChunk(hook.MessageDelta, "s1", "the answer")
	sub.Subagent = inA
	rows, _ = c.mapped(sub, hooksSource())
	require.Len(t, rows, 1)
	assert.Empty(t, bodyOf[ledger.AssistantText](t, rows[0]).Reply)
}

func TestMap_AJoinedMessageJoinsItsReply(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	c.mapped(canonical.Event{Kind: hook.TurnStop, Message: "the answer"}, hooksSource())
	mid := chunk("m1", "unrelated")
	mid.Delta.Index = 1

	rows, _ := c.mapped(mid, hooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, ledger.ReplyID(turnID), bodyOf[ledger.AssistantText](t, rows[0]).Reply)
}

func TestMap_AMessageStaysInTheTurnItBeganIn(
	t *testing.T,
) {
	c := liveChatRows(t)
	first := c.typed("one")
	c.mapped(chunk("m1", "hel"), hooksSource())
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "two", Origin: ledger.OriginProvider}
	c.mapped(canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-2"}, s)
	second, ok := c.st.RunningTurn()
	require.True(t, ok)

	late := finalChunk(hook.MessageDelta, "m1", "lo")
	late.Delta.Index = 1
	rows, _ := c.mapped(late, hooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, first, rows[0].TurnID)

	rows, _ = c.mapped(chunk("m2", "new"), hooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, second.ID, rows[0].TurnID)
}

func TestMap_AMessageOfNoTurnIsRefused(
	t *testing.T,
) {
	c := liveChatRows(t)

	_, _, err := transcript.Map(c.st, chunk("m1", "x"), hooksSource(), transcript.PayloadRefs{})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
	_, _, err = transcript.Map(c.st, canonical.Event{
		Kind:     hook.MessageComplete,
		Complete: &canonical.MessageComplete{MessageID: "m1", Text: "x"},
	}, hooksSource(), transcript.PayloadRefs{})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
}

func TestMap_AWholeMessageIsRecordedOnceInItsTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	c.mapped(chunk("m1", "hel"), hooksSource())
	complete := canonical.Event{
		Kind:     hook.MessageComplete,
		Complete: &canonical.MessageComplete{MessageID: "m1", Text: "hello", Phase: "final"},
	}

	rows, _ := c.mapped(complete, hooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.IndexComplete, bodyOf[ledger.AssistantText](t, rows[0]).Index)

	again, _ := c.mapped(complete, hooksSource())
	assert.Empty(t, again)
	none, _ := c.mapped(canonical.Event{Kind: hook.MessageComplete}, hooksSource())
	assert.Empty(t, none)
	empty, _ := c.mapped(canonical.Event{
		Kind: hook.MessageComplete, Complete: &canonical.MessageComplete{MessageID: "m2"},
	}, hooksSource())
	assert.Empty(t, empty, "a message that says nothing writes no row")
}
