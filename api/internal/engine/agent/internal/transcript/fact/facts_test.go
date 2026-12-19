package fact_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestMap_UnsequencedDeltaWritesNoRow(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")

	rows, fx := c.Mapped(mapfix.Delta(model.HookMessageDelta, "m1", "hel"), mapfix.HooksSource())

	assert.Empty(t, rows)
	require.NotNil(t, fx.Live)
	assert.Equal(t, delta.RowDraftDelta{TurnID: turnID, ID: "m1", Text: "hel"}, *fx.Live)
}

func TestMap_TheOtherStreamsAreOnlyShown(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	for name, tc := range map[string]struct {
		Ev       model.CanonicalEvent
		kind, id string
		replace  bool
	}{
		"reasoning":   {mapfix.Delta(model.HookReasoningDelta, "r1", "hm"), delta.KindReasoning, "r1", false},
		"tool output": {mapfix.Delta(model.HookToolOutputDelta, "t1", "out"), delta.KindToolOutput, "t1", false},
		"diff":        {mapfix.Delta(model.HookDiffUpdate, "", "+x"), delta.KindDiff, "pt-9", true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			tc.Ev.Delta.TurnID = "pt-9"
			rows, fx := c.Mapped(tc.Ev, mapfix.HooksSource())
			assert.Empty(t, rows)
			require.NotNil(t, fx.Live)
			assert.Equal(t, tc.kind, fx.Live.Kind)
			assert.Equal(t, tc.id, fx.Live.ID)
			assert.Equal(t, tc.replace, fx.Live.Replace)
		})
	}

	for _, ev := range []model.CanonicalEvent{
		{Kind: model.HookMessageDelta},
		mapfix.Delta(model.HookMessageDelta, "", "no block"),
		mapfix.Delta(model.HookReasoningDelta, "r1", ""),
	} {
		rows, fx := c.Mapped(ev, mapfix.HooksSource())
		assert.Empty(t, rows)
		assert.Nil(t, fx.Live)
	}
}

func TestMap_ANumberedChunkIsRecordedOnce(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	chunk := mapfix.Chunk("m1", "hel")

	rows, fx := c.Mapped(chunk, mapfix.HooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, mapfix.Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	require.NotNil(t, fx.Live)
	assert.True(t, fx.Live.Numbered)

	again, _ := c.Mapped(chunk, mapfix.HooksSource())
	assert.Empty(t, again, "a retried chunk is recorded once")
}

func TestMap_AChunkAfterTheTurnEndedJoinsItsReply(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	inA := &model.SubagentEvent{ID: "A"}
	c.Mapped(model.CanonicalEvent{Kind: model.HookSubagentPre, Subagent: inA}, mapfix.HooksSource())
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, Message: "the answer"}, mapfix.HooksSource())

	rows, _ := c.Mapped(mapfix.FinalChunk(model.HookMessageDelta, "m1", "the answer"), mapfix.HooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, ledger.ReplyID(turnID), mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Reply)
	sub := mapfix.FinalChunk(model.HookMessageDelta, "s1", "the answer")
	sub.Subagent = inA
	rows, _ = c.Mapped(sub, mapfix.HooksSource())
	require.Len(t, rows, 1)
	assert.Empty(t, mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Reply)
}

func TestMap_AJoinedMessageJoinsItsReply(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, Message: "the answer"}, mapfix.HooksSource())
	mid := mapfix.Chunk("m1", "unrelated")
	mid.Delta.Index = 1

	rows, _ := c.Mapped(mid, mapfix.HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, ledger.ReplyID(turnID), mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Reply)
}

func TestMap_AMessageStaysInTheTurnItBeganIn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	first := c.Typed("one")
	c.Mapped(mapfix.Chunk("m1", "hel"), mapfix.HooksSource())
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "two", Origin: ledger.OriginProvider}
	c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-2"}, s)
	second, ok := c.St.RunningTurn()
	require.True(t, ok)

	late := mapfix.FinalChunk(model.HookMessageDelta, "m1", "lo")
	late.Delta.Index = 1
	rows, _ := c.Mapped(late, mapfix.HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, first, rows[0].TurnID)

	rows, _ = c.Mapped(mapfix.Chunk("m2", "new"), mapfix.HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, second.ID, rows[0].TurnID)
}

func TestMap_AMessageOfNoTurnIsRefused(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)

	_, _, err := transcript.Map(c.St, mapfix.Chunk("m1", "x"), mapfix.HooksSource(), payload.Refs{})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
	_, _, err = transcript.Map(c.St, model.CanonicalEvent{
		Kind:     model.HookMessageComplete,
		Complete: &model.MessageComplete{MessageID: "m1", Text: "x"},
	}, mapfix.HooksSource(), payload.Refs{})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
}

func TestMap_AWholeMessageIsRecordedOnceInItsTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(mapfix.Chunk("m1", "hel"), mapfix.HooksSource())
	complete := model.CanonicalEvent{
		Kind:     model.HookMessageComplete,
		Complete: &model.MessageComplete{MessageID: "m1", Text: "hello", Phase: "final"},
	}

	rows, _ := c.Mapped(complete, mapfix.HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.IndexComplete, mapfix.BodyOf[ledger.AssistantText](t, rows[0]).Index)

	again, _ := c.Mapped(complete, mapfix.HooksSource())
	assert.Empty(t, again)
	none, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookMessageComplete}, mapfix.HooksSource())
	assert.Empty(t, none)
	empty, _ := c.Mapped(model.CanonicalEvent{
		Kind: model.HookMessageComplete, Complete: &model.MessageComplete{MessageID: "m2"},
	}, mapfix.HooksSource())
	assert.Empty(t, empty, "a message that says nothing writes no row")
}
