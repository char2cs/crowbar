package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

func TestMap_ATypedPromptOpensATurnWithItsWords(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "hello", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindUserMessage, ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, "hello", mapfix.BodyOf[ledger.UserMessage](t, rows[0]).Text)
	started := mapfix.BodyOf[ledger.TurnStarted](t, rows[1])
	assert.Equal(t, "pt-1", started.ProviderTurnID)
	assert.Equal(t, "run-1", started.RunnerID)
	assert.Equal(t, rows[0].TurnID, rows[1].TurnID)
}

func TestMap_ARepeatedUserPromptOpensNoSecondTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("hello")
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "hello", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	assert.Empty(t, rows)
}

func TestMap_ThePendingPromptsWordsInTheRunningTurnHandItOverToThatTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	running := c.Typed("count to ten")
	c.Commit(mapfix.CrowbarPrompt(t, "req-2", "then say hi", ledger.DeliveryType))
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "then say hi", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindPromptSettled}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.PromptSettled{RequestID: "req-2", Consumed: true, Reason: ledger.ReasonJoinedTurn},
		mapfix.BodyOf[ledger.PromptSettled](t, rows[0]))
	turn, ok := c.St.RunningTurn()
	require.True(t, ok, "the running turn goes on")
	assert.Equal(t, running, turn.ID)
}

func TestMap_APromptOpensNoTurnWhereNoneMayStart(
	t *testing.T,
) {
	prompt := model.CanonicalEvent{Kind: model.HookUserPrompt}
	unheld := mapfix.HooksSource()
	unheld.Held = false
	other := mapfix.HooksSource()
	other.RunnerID = "run-2"
	nested := prompt
	nested.Subagent = &model.SubagentEvent{ID: "A"}

	for name, tc := range map[string]struct {
		Ev  model.CanonicalEvent
		src row.Source
	}{
		"unheld":        {prompt, unheld},
		"another CLI":   {prompt, other},
		"in a subagent": {nested, mapfix.HooksSource()},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			rows, _ := mapfix.LiveChatRows(t).Mapped(tc.Ev, tc.src)
			assert.Empty(t, rows)
		})
	}
}

func TestMap_APromptSupersedesTheRunningTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	first := c.Typed("one")
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "two", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-2"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindTurnEnded, ledger.KindUserMessage, ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, first, rows[0].TurnID)
	assert.Equal(t, ledger.ReasonSuperseded, mapfix.BodyOf[ledger.TurnEnded](t, rows[0]).Reason)
}

func TestMap_TypedWordsOfACrowbarPromptStartItsTurn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(mapfix.CrowbarPrompt(t, "req-1", "do it", ledger.DeliveryRestart))
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "do it", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt}, s)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, "T-req-1", rows[0].TurnID)
	assert.Equal(t, "req-1", mapfix.BodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
}

func TestMap_AWordlessTurnStartClaimsTheOldestPendingPrompt(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(mapfix.CrowbarPrompt(t, "req-1", "first", ledger.DeliveryRestart), mapfix.CrowbarPrompt(t, "req-2", "second", ledger.DeliveryRestart))
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, "T-req-1", rows[0].TurnID)
	assert.Equal(t, "req-1", mapfix.BodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
}

func TestMap_AWordlessTurnStartWithNothingPendingOpensNoEmptyRow(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

	assert.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, mapfix.Kinds(rows))
}

func TestMap_TypedWordsOfAnotherRunnersPromptAreItsOwn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(mapfix.Row(t, ledger.KindUserMessage, "T-req-1", "", ledger.UserMessage{
		RequestID: "req-1", Text: "do it", Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryRestart, RunnerID: "run-0",
	}))
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "do it", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt}, s)

	require.Equal(t, []ledger.Kind{ledger.KindUserMessage, ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.NotEqual(t, "T-req-1", rows[1].TurnID)
	assert.Empty(t, mapfix.BodyOf[ledger.TurnStarted](t, rows[1]).RequestID)
}

func TestMap_ATypedPromptIsReceivedAsARestartedOneIs(
	t *testing.T,
) {
	const text = "![shot](chats/chat-1/attachments/a.png) what is this"
	for _, delivery := range []string{ledger.DeliveryRestart, ledger.DeliveryType} {
		t.Run(delivery+"/by its words", func(
			t *testing.T,
		) {
			c := mapfix.LiveChatRows(t)
			c.Commit(mapfix.CrowbarPrompt(t, "req-1", text, delivery))
			s := mapfix.HooksSource()
			s.Prompt = row.Prompt{Text: text, Origin: ledger.OriginProvider}

			rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)

			require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, mapfix.Kinds(rows))
			assert.Equal(t, "req-1", mapfix.BodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
			assert.Empty(t, c.St.PendingPrompts())
		})
		t.Run(delivery+"/never taken", func(
			t *testing.T,
		) {
			c := mapfix.LiveChatRows(t)
			c.Commit(mapfix.CrowbarPrompt(t, "req-1", text, delivery))

			rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookIdle}, mapfix.HooksSource())

			require.Equal(t, []ledger.Kind{ledger.KindPromptSettled}, mapfix.Kinds(rows))
			assert.Equal(t, ledger.ReasonNotAcknowledged, mapfix.BodyOf[ledger.PromptSettled](t, rows[0]).Reason)
		})
	}
}

func TestRegression_OpenProviderTurn_ATypedPromptNamingTheEndedTurnOpensItsOwn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("R1")
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"}, mapfix.HooksSource())
	c.Commit(mapfix.CrowbarPrompt(t, "req-2", "R2", ledger.DeliveryType))
	stale := mapfix.HooksSource()
	stale.Prompt = row.Prompt{Text: "R2", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, stale)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, "req-2", mapfix.BodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
	assert.Empty(t, c.St.PendingPrompts(), "its turn is the prompt's acknowledgement")
	running, ok := c.St.RunningTurn()
	require.True(t, ok)

	ended, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2"}, mapfix.HooksSource())

	assert.Equal(t, running.ID, ended[0].TurnID, "the turn's own end, under the id its hooks carry from here")
	_, stillRunning := c.St.RunningTurn()
	assert.False(t, stillRunning)
}

func TestOpenProviderTurn_ARetryAfterTheTurnEndedOpensNothing(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("R1")
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"}, mapfix.HooksSource())
	again := mapfix.HooksSource()
	again.Prompt = row.Prompt{Text: "R1", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, again)

	assert.Empty(t, rows)
}

func TestRegression_OpenProviderTurn_ATypedPromptNamingAnEndedTurnsOwnEndId(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("R1")
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"}, mapfix.HooksSource())
	c.Commit(mapfix.CrowbarPrompt(t, "req-2", "R2", ledger.DeliveryType))
	stale := mapfix.HooksSource()
	stale.Prompt = row.Prompt{Text: "R2", Origin: ledger.OriginProvider}
	c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, stale)
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2"}, mapfix.HooksSource())
	c.Commit(mapfix.CrowbarPrompt(t, "req-3", "R3", ledger.DeliveryType))
	stale3 := mapfix.HooksSource()
	stale3.Prompt = row.Prompt{Text: "R3", Origin: ledger.OriginProvider}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-2"}, stale3)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Empty(t, mapfix.BodyOf[ledger.TurnStarted](t, rows[0]).ProviderTurnID, "pt-2 is the ended turn's, not this one's")
	running, ok := c.St.RunningTurn()
	require.True(t, ok)

	ended, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-3"}, mapfix.HooksSource())

	require.NotEmpty(t, ended)
	assert.Equal(t, running.ID, ended[len(ended)-1].TurnID, "its own end, not a turn the ledger never ran")
}

func TestRegression_Map_AnAnswerUnderATurnIdTheChatNeverHadOpensThatTurn(
	t *testing.T,
) {
	c, first := mapfix.EndedTurn(t)

	rows, _ := c.Mapped(mapfix.AnswerIn("pt-2", "m2", "MANGO"), mapfix.OpensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted, ledger.KindAssistantText}, mapfix.Kinds(rows))
	started := mapfix.BodyOf[ledger.TurnStarted](t, rows[0])
	assert.Equal(t, "pt-2", started.ProviderTurnID)
	assert.Equal(t, "run-1", started.RunnerID)
	assert.Equal(t, rows[0].TurnID, rows[1].TurnID, "the answer is the new turn's")
	assert.NotEqual(t, first, rows[0].TurnID)
	running, ok := c.St.RunningTurn()
	require.True(t, ok, "the chat is working while the CLI answers")
	assert.Equal(t, rows[0].TurnID, running.ID)

	ended, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2", Message: "MANGO"}, mapfix.OpensTurns())

	assert.Equal(t, running.ID, ended[len(ended)-1].TurnID)
	_, ok = c.St.RunningTurn()
	assert.False(t, ok)
}

func TestRegression_Map_AnEndUnderATurnIdTheChatNeverHadOpensAndEndsThatTurn(
	t *testing.T,
) {
	c, first := mapfix.EndedTurn(t)

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-2", Message: "MANGO"}, mapfix.OpensTurns())

	require.Equal(t, ledger.KindTurnStarted, rows[0].Kind)
	assert.Equal(t, "pt-2", mapfix.BodyOf[ledger.TurnStarted](t, rows[0]).ProviderTurnID)
	assert.Equal(t, ledger.KindTurnEnded, rows[len(rows)-1].Kind)
	assert.Equal(t, rows[0].TurnID, rows[len(rows)-1].TurnID)
	assert.NotEqual(t, first, rows[0].TurnID)

	late, _ := c.Mapped(mapfix.AnswerIn("pt-2", "m2", "MANGO"), mapfix.OpensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, mapfix.Kinds(late), "a late answer of the ended turn opens nothing")
	assert.Equal(t, rows[0].TurnID, late[0].TurnID)
	_, ok := c.St.RunningTurn()
	assert.False(t, ok)
}

func TestRegression_Map_ALateEventOfAnEndedTurnOpensNothing(
	t *testing.T,
) {
	c, first := mapfix.EndedTurn(t)
	c.Mapped(mapfix.AnswerIn("pt-2", "m2", "MANGO"), mapfix.OpensTurns())
	second, _ := c.St.RunningTurn()

	late, _ := c.Mapped(mapfix.AnswerIn("pt-1", "m1", "1, 2, 3"), mapfix.OpensTurns())
	stop, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1", Message: "1, 2, 3"}, mapfix.OpensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, mapfix.Kinds(late))
	assert.Equal(t, first, late[0].TurnID, "its own turn's")
	for _, r := range stop {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind)
	}
	running, ok := c.St.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, second.ID, running.ID, "the new turn goes on")
}

func TestMap_AnEventUnderAnotherTurnIdWhileATurnRunsIsThatTurns(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	first := c.Typed("count")

	rows, _ := c.Mapped(mapfix.AnswerIn("pt-2", "m2", "MANGO"), mapfix.OpensTurns())
	stop, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-9"}, mapfix.OpensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, mapfix.Kinds(rows))
	assert.Equal(t, first, rows[0].TurnID)
	for _, r := range stop {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind)
	}
	running, ok := c.St.RunningTurn()
	require.True(t, ok, "an end naming another turn is late and closes nothing")
	assert.Equal(t, first, running.ID)
}

func TestMap_OnlyAnEventTheDescriptorNamesOpensATurn(
	t *testing.T,
) {
	c, first := mapfix.EndedTurn(t)

	rows, _ := c.Mapped(mapfix.AnswerIn("pt-2", "m2", "MANGO"), mapfix.HooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, mapfix.Kinds(rows))
	assert.Equal(t, first, rows[0].TurnID)

	notLive := mapfix.OpensTurns()
	notLive.RunnerID = "run-0"
	rows, _ = c.Mapped(mapfix.AnswerIn("pt-3", "m3", "KIWI"), notLive)
	for _, r := range rows {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind, "a runner that is not live opens no turn")
	}
}
