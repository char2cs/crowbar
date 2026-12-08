package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestMap_UnsequencedDeltaWritesNoRow(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")

	rows, fx := c.mapped(delta(model.HookMessageDelta, "m1", "hel"), hooksSource())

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
		ev       model.CanonicalEvent
		kind, id string
		replace  bool
	}{
		"reasoning":   {delta(model.HookReasoningDelta, "r1", "hm"), transcript.KindReasoning, "r1", false},
		"tool output": {delta(model.HookToolOutputDelta, "t1", "out"), transcript.KindToolOutput, "t1", false},
		"diff":        {delta(model.HookDiffUpdate, "", "+x"), transcript.KindDiff, "pt-9", true},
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

	for _, ev := range []model.CanonicalEvent{
		{Kind: model.HookMessageDelta},
		delta(model.HookMessageDelta, "", "no block"),
		delta(model.HookReasoningDelta, "r1", ""),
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
	inA := &model.SubagentEvent{ID: "A"}
	c.mapped(model.CanonicalEvent{Kind: model.HookSubagentPre, Subagent: inA}, hooksSource())
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, Message: "the answer"}, hooksSource())

	rows, _ := c.mapped(finalChunk(model.HookMessageDelta, "m1", "the answer"), hooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, ledger.ReplyID(turnID), bodyOf[ledger.AssistantText](t, rows[0]).Reply)
	sub := finalChunk(model.HookMessageDelta, "s1", "the answer")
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
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, Message: "the answer"}, hooksSource())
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
	c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-2"}, s)
	second, ok := c.st.RunningTurn()
	require.True(t, ok)

	late := finalChunk(model.HookMessageDelta, "m1", "lo")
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
	_, _, err = transcript.Map(c.st, model.CanonicalEvent{
		Kind:     model.HookMessageComplete,
		Complete: &model.MessageComplete{MessageID: "m1", Text: "x"},
	}, hooksSource(), transcript.PayloadRefs{})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
}

func TestMap_AWholeMessageIsRecordedOnceInItsTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	c.mapped(chunk("m1", "hel"), hooksSource())
	complete := model.CanonicalEvent{
		Kind:     model.HookMessageComplete,
		Complete: &model.MessageComplete{MessageID: "m1", Text: "hello", Phase: "final"},
	}

	rows, _ := c.mapped(complete, hooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.IndexComplete, bodyOf[ledger.AssistantText](t, rows[0]).Index)

	again, _ := c.mapped(complete, hooksSource())
	assert.Empty(t, again)
	none, _ := c.mapped(model.CanonicalEvent{Kind: model.HookMessageComplete}, hooksSource())
	assert.Empty(t, none)
	empty, _ := c.mapped(model.CanonicalEvent{
		Kind: model.HookMessageComplete, Complete: &model.MessageComplete{MessageID: "m2"},
	}, hooksSource())
	assert.Empty(t, empty, "a message that says nothing writes no row")
}
