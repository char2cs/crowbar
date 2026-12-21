package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestMap_UnsequencedDeltaWritesNoRow(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")

	rows, fx := c.Mapped(Delta(canonical.HookMessageDelta, "m1", "hel"), HooksSource())

	assert.Empty(t, rows)
	require.NotNil(t, fx.Live)
	assert.Equal(t, delta.RowDraftDelta{TurnID: turnID, ID: "m1", Text: "hel"}, *fx.Live)
}

func TestMap_TheOtherStreamsAreOnlyShown(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	for name, tc := range map[string]struct {
		Ev       canonical.Event
		kind, id string
		replace  bool
	}{
		"reasoning":   {Delta(canonical.HookReasoningDelta, "r1", "hm"), delta.KindReasoning, "r1", false},
		"tool output": {Delta(canonical.HookToolOutputDelta, "t1", "out"), delta.KindToolOutput, "t1", false},
		"diff":        {Delta(canonical.HookDiffUpdate, "", "+x"), delta.KindDiff, "pt-9", true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			tc.Ev.Delta.TurnID = "pt-9"
			rows, fx := c.Mapped(tc.Ev, HooksSource())
			assert.Empty(t, rows)
			require.NotNil(t, fx.Live)
			assert.Equal(t, tc.kind, fx.Live.Kind)
			assert.Equal(t, tc.id, fx.Live.ID)
			assert.Equal(t, tc.replace, fx.Live.Replace)
		})
	}

	for _, ev := range []canonical.Event{
		{Kind: canonical.HookMessageDelta},
		Delta(canonical.HookMessageDelta, "", "no block"),
		Delta(canonical.HookReasoningDelta, "r1", ""),
	} {
		rows, fx := c.Mapped(ev, HooksSource())
		assert.Empty(t, rows)
		assert.Nil(t, fx.Live)
	}
}

func TestMap_ANumberedChunkIsRecordedOnce(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	chunk := Chunk("m1", "hel")

	rows, fx := c.Mapped(chunk, HooksSource())
	require.Equal(t, []modelledger.Kind{ledgerrow.KindAssistantText}, Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	require.NotNil(t, fx.Live)
	assert.True(t, fx.Live.Numbered)

	again, _ := c.Mapped(chunk, HooksSource())
	assert.Empty(t, again, "a retried chunk is recorded once")
}

func TestMap_AChunkAfterTheTurnEndedJoinsItsReply(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	inA := &subagent.Event{ID: "A"}
	c.Mapped(canonical.Event{Kind: canonical.HookSubagentPre, Subagent: inA}, HooksSource())
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "the answer"}, HooksSource())

	rows, _ := c.Mapped(FinalChunk(canonical.HookMessageDelta, "m1", "the answer"), HooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, ledgermessage.ReplyID(turnID), BodyOf[ledgermessage.AssistantText](t, rows[0]).Reply)
	sub := FinalChunk(canonical.HookMessageDelta, "s1", "the answer")
	sub.Subagent = inA
	rows, _ = c.Mapped(sub, HooksSource())
	require.Len(t, rows, 1)
	assert.Empty(t, BodyOf[ledgermessage.AssistantText](t, rows[0]).Reply)
}

func TestMap_AJoinedMessageJoinsItsReply(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, Message: "the answer"}, HooksSource())
	mid := Chunk("m1", "unrelated")
	mid.Delta.Index = 1

	rows, _ := c.Mapped(mid, HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, ledgermessage.ReplyID(turnID), BodyOf[ledgermessage.AssistantText](t, rows[0]).Reply)
}

func TestMap_AMessageStaysInTheTurnItBeganIn(
	t *testing.T,
) {
	c := LiveChatRows(t)
	first := c.Typed("one")
	c.Mapped(Chunk("m1", "hel"), HooksSource())
	s := HooksSource()
	s.Prompt = ingest.Prompt{Text: "two", Origin: ledgerprompt.OriginProvider}
	c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-2"}, s)
	second, ok := c.St.RunningTurn()
	require.True(t, ok)

	late := FinalChunk(canonical.HookMessageDelta, "m1", "lo")
	late.Delta.Index = 1
	rows, _ := c.Mapped(late, HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, first, rows[0].TurnID)

	rows, _ = c.Mapped(Chunk("m2", "new"), HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, second.ID, rows[0].TurnID)
}

func TestMap_AMessageOfNoTurnIsRefused(
	t *testing.T,
) {
	c := LiveChatRows(t)

	_, _, err := mapper.Map(c.St, Chunk("m1", "x"), HooksSource(), ingest.Refs{})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
	_, _, err = mapper.Map(c.St, canonical.Event{
		Kind:     canonical.HookMessageComplete,
		Complete: &canonical.MessageComplete{MessageID: "m1", Text: "x"},
	}, HooksSource(), ingest.Refs{})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
}

func TestMap_AWholeMessageIsRecordedOnceInItsTurn(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	c.Mapped(Chunk("m1", "hel"), HooksSource())
	complete := canonical.Event{
		Kind:     canonical.HookMessageComplete,
		Complete: &canonical.MessageComplete{MessageID: "m1", Text: "hello", Phase: "final"},
	}

	rows, _ := c.Mapped(complete, HooksSource())
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledgermessage.IndexComplete, BodyOf[ledgermessage.AssistantText](t, rows[0]).Index)

	again, _ := c.Mapped(complete, HooksSource())
	assert.Empty(t, again)
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookMessageComplete}, HooksSource())
	assert.Empty(t, none)
	empty, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookMessageComplete, Complete: &canonical.MessageComplete{MessageID: "m2"},
	}, HooksSource())
	assert.Empty(t, empty, "a message that says nothing writes no row")
}
