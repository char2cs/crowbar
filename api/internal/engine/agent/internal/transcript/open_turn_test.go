package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestMap_ATypedPromptOpensATurnWithItsWords(
	t *testing.T,
) {
	c := liveChatRows(t)
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "hello", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindUserMessage, ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, "hello", bodyOf[ledger.UserMessage](t, rows[0]).Text)
	started := bodyOf[ledger.TurnStarted](t, rows[1])
	assert.Equal(t, "pt-1", started.ProviderTurnID)
	assert.Equal(t, "run-1", started.RunnerID)
	assert.Equal(t, rows[0].TurnID, rows[1].TurnID)
}

func TestMap_ARepeatedUserPromptOpensNoSecondTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("hello")
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "hello", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	assert.Empty(t, rows)
}

func TestMap_ThePendingPromptsWordsInTheRunningTurnHandItOverToThatTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	running := c.typed("count to ten")
	c.commit(crowbarPrompt(t, "req-2", "then say hi", ledger.DeliveryType))
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "then say hi", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindPromptSettled}, kinds(rows))
	assert.Equal(t, ledger.PromptSettled{RequestID: "req-2", Consumed: true, Reason: ledger.ReasonJoinedTurn},
		bodyOf[ledger.PromptSettled](t, rows[0]))
	turn, ok := c.st.RunningTurn()
	require.True(t, ok, "the running turn goes on")
	assert.Equal(t, running, turn.ID)
}

func TestMap_APromptOpensNoTurnWhereNoneMayStart(
	t *testing.T,
) {
	prompt := model.CanonicalEvent{Kind: model.HookUserPrompt}
	unheld := hooksSource()
	unheld.Held = false
	other := hooksSource()
	other.RunnerID = "run-2"
	nested := prompt
	nested.Subagent = &model.SubagentEvent{ID: "A"}

	for name, tc := range map[string]struct {
		ev  model.CanonicalEvent
		src transcript.RowSource
	}{
		"unheld":        {prompt, unheld},
		"another CLI":   {prompt, other},
		"in a subagent": {nested, hooksSource()},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			rows, _ := liveChatRows(t).mapped(tc.ev, tc.src)
			assert.Empty(t, rows)
		})
	}
}

func TestMap_APromptSupersedesTheRunningTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	first := c.typed("one")
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "two", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-2"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindTurnEnded, ledger.KindUserMessage, ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, first, rows[0].TurnID)
	assert.Equal(t, ledger.ReasonSuperseded, bodyOf[ledger.TurnEnded](t, rows[0]).Reason)
}

func TestMap_TypedWordsOfACrowbarPromptStartItsTurn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.commit(crowbarPrompt(t, "req-1", "do it", ledger.DeliveryRestart))
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "do it", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt}, s)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, "T-req-1", rows[0].TurnID)
	assert.Equal(t, "req-1", bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
}

func TestMap_AWordlessTurnStartClaimsTheOldestPendingPrompt(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.commit(crowbarPrompt(t, "req-1", "first", ledger.DeliveryRestart), crowbarPrompt(t, "req-2", "second", ledger.DeliveryRestart))
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, "T-req-1", rows[0].TurnID)
	assert.Equal(t, "req-1", bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
}

func TestMap_AWordlessTurnStartWithNothingPendingOpensNoEmptyRow(
	t *testing.T,
) {
	c := liveChatRows(t)
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	assert.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
}

func TestMap_TypedWordsOfAnotherRunnersPromptAreItsOwn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.commit(row(t, ledger.KindUserMessage, "T-req-1", "", ledger.UserMessage{
		RequestID: "req-1", Text: "do it", Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryRestart, RunnerID: "run-0",
	}))
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "do it", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt}, s)

	require.Equal(t, []ledger.Kind{ledger.KindUserMessage, ledger.KindTurnStarted}, kinds(rows))
	assert.NotEqual(t, "T-req-1", rows[1].TurnID)
	assert.Empty(t, bodyOf[ledger.TurnStarted](t, rows[1]).RequestID)
}

func TestMap_ATypedPromptIsReceivedAsARestartedOneIs(
	t *testing.T,
) {
	const text = "![shot](chats/chat-1/attachments/a.png) what is this"
	for _, delivery := range []string{ledger.DeliveryRestart, ledger.DeliveryType} {
		t.Run(delivery+"/by its words", func(
			t *testing.T,
		) {
			c := liveChatRows(t)
			c.commit(crowbarPrompt(t, "req-1", text, delivery))
			s := hooksSource()
			s.Prompt = transcript.RowPrompt{Text: text, Origin: ledger.OriginProvider}

			rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

			require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
			assert.Equal(t, "req-1", bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
			assert.Empty(t, c.st.PendingPrompts())
		})
		t.Run(delivery+"/never taken", func(
			t *testing.T,
		) {
			c := liveChatRows(t)
			c.commit(crowbarPrompt(t, "req-1", text, delivery))

			rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookIdle}, hooksSource())

			require.Equal(t, []ledger.Kind{ledger.KindPromptSettled}, kinds(rows))
			assert.Equal(t, ledger.ReasonNotAcknowledged, bodyOf[ledger.PromptSettled](t, rows[0]).Reason)
		})
	}
}

func TestRegression_OpenProviderTurn_ATypedPromptNamingTheEndedTurnOpensItsOwn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("R1")
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"}, hooksSource())
	c.commit(crowbarPrompt(t, "req-2", "R2", ledger.DeliveryType))
	stale := hooksSource()
	stale.Prompt = transcript.RowPrompt{Text: "R2", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, stale)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, "req-2", bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
	assert.Empty(t, c.st.PendingPrompts(), "its turn is the prompt's acknowledgement")
	running, ok := c.st.RunningTurn()
	require.True(t, ok)

	ended, _ := c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2"}, hooksSource())

	assert.Equal(t, running.ID, ended[0].TurnID, "the turn's own end, under the id its hooks carry from here")
	_, stillRunning := c.st.RunningTurn()
	assert.False(t, stillRunning)
}

func TestOpenProviderTurn_ARetryAfterTheTurnEndedOpensNothing(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("R1")
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"}, hooksSource())
	again := hooksSource()
	again.Prompt = transcript.RowPrompt{Text: "R1", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, again)

	assert.Empty(t, rows)
}

func TestRegression_OpenProviderTurn_ATypedPromptNamingAnEndedTurnsOwnEndId(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("R1")
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"}, hooksSource())
	c.commit(crowbarPrompt(t, "req-2", "R2", ledger.DeliveryType))
	stale := hooksSource()
	stale.Prompt = transcript.RowPrompt{Text: "R2", Origin: ledger.OriginProvider}
	c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, stale)
	c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2"}, hooksSource())
	c.commit(crowbarPrompt(t, "req-3", "R3", ledger.DeliveryType))
	stale3 := hooksSource()
	stale3.Prompt = transcript.RowPrompt{Text: "R3", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-2"}, stale3)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
	assert.Empty(t, bodyOf[ledger.TurnStarted](t, rows[0]).ProviderTurnID, "pt-2 is the ended turn's, not this one's")
	running, ok := c.st.RunningTurn()
	require.True(t, ok)

	ended, _ := c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-3"}, hooksSource())

	require.NotEmpty(t, ended)
	assert.Equal(t, running.ID, ended[len(ended)-1].TurnID, "its own end, not a turn the ledger never ran")
}

func TestRegression_Map_AnAnswerUnderATurnIdTheChatNeverHadOpensThatTurn(
	t *testing.T,
) {
	c, first := endedTurn(t)

	rows, _ := c.mapped(answerIn("pt-2", "m2", "MANGO"), opensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted, ledger.KindAssistantText}, kinds(rows))
	started := bodyOf[ledger.TurnStarted](t, rows[0])
	assert.Equal(t, "pt-2", started.ProviderTurnID)
	assert.Equal(t, "run-1", started.RunnerID)
	assert.Equal(t, rows[0].TurnID, rows[1].TurnID, "the answer is the new turn's")
	assert.NotEqual(t, first, rows[0].TurnID)
	running, ok := c.st.RunningTurn()
	require.True(t, ok, "the chat is working while the CLI answers")
	assert.Equal(t, rows[0].TurnID, running.ID)

	ended, _ := c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2", Message: "MANGO"}, opensTurns())

	assert.Equal(t, running.ID, ended[len(ended)-1].TurnID)
	_, ok = c.st.RunningTurn()
	assert.False(t, ok)
}

func TestRegression_Map_AnEndUnderATurnIdTheChatNeverHadOpensAndEndsThatTurn(
	t *testing.T,
) {
	c, first := endedTurn(t)

	rows, _ := c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2", Message: "MANGO"}, opensTurns())

	require.Equal(t, ledger.KindTurnStarted, rows[0].Kind)
	assert.Equal(t, "pt-2", bodyOf[ledger.TurnStarted](t, rows[0]).ProviderTurnID)
	assert.Equal(t, ledger.KindTurnEnded, rows[len(rows)-1].Kind)
	assert.Equal(t, rows[0].TurnID, rows[len(rows)-1].TurnID)
	assert.NotEqual(t, first, rows[0].TurnID)

	late, _ := c.mapped(answerIn("pt-2", "m2", "MANGO"), opensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(late), "a late answer of the ended turn opens nothing")
	assert.Equal(t, rows[0].TurnID, late[0].TurnID)
	_, ok := c.st.RunningTurn()
	assert.False(t, ok)
}

func TestRegression_Map_ALateEventOfAnEndedTurnOpensNothing(
	t *testing.T,
) {
	c, first := endedTurn(t)
	c.mapped(answerIn("pt-2", "m2", "MANGO"), opensTurns())
	second, _ := c.st.RunningTurn()

	late, _ := c.mapped(answerIn("pt-1", "m1", "1, 2, 3"), opensTurns())
	stop, _ := c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1", Message: "1, 2, 3"}, opensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(late))
	assert.Equal(t, first, late[0].TurnID, "its own turn's")
	for _, r := range stop {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind)
	}
	running, ok := c.st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, second.ID, running.ID, "the new turn goes on")
}

func TestMap_AnEventUnderAnotherTurnIdWhileATurnRunsIsThatTurns(
	t *testing.T,
) {
	c := liveChatRows(t)
	first := c.typed("count")

	rows, _ := c.mapped(answerIn("pt-2", "m2", "MANGO"), opensTurns())
	stop, _ := c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-9"}, opensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(rows))
	assert.Equal(t, first, rows[0].TurnID)
	for _, r := range stop {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind)
	}
	running, ok := c.st.RunningTurn()
	require.True(t, ok, "an end naming another turn is late and closes nothing")
	assert.Equal(t, first, running.ID)
}

func TestMap_OnlyAnEventTheDescriptorNamesOpensATurn(
	t *testing.T,
) {
	c, first := endedTurn(t)

	rows, _ := c.mapped(answerIn("pt-2", "m2", "MANGO"), hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(rows))
	assert.Equal(t, first, rows[0].TurnID)

	notLive := opensTurns()
	notLive.RunnerID = "run-0"
	rows, _ = c.mapped(answerIn("pt-3", "m3", "KIWI"), notLive)
	for _, r := range rows {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind, "a runner that is not live opens no turn")
	}
}
