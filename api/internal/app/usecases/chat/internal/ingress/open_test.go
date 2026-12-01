package ingress

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	engineagents "github.com/char2cs/crowbar/api/internal/engine/agents"
)

func TestRegression_OpenProviderTurn_ATypedPromptNamingTheEndedTurnOpensItsOwn(t *testing.T) {
	c := liveChatRows(t)
	c.typed("R1")
	c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-1"}, hooksSource())
	c.commit(crowbarPrompt(t, "req-2", "R2", ledger.DeliveryType))
	stale := hooksSource()
	stale.Prompt = Prompt{Text: "R2", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookUserPrompt, TurnID: "pt-1"}, stale)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, "req-2", bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
	assert.Empty(t, c.st.PendingPrompts(), "its turn is the prompt's acknowledgement")
	running, ok := c.st.RunningTurn()
	require.True(t, ok)

	ended, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-2"}, hooksSource())

	assert.Equal(t, running.ID, ended[0].TurnID, "the turn's own end, under the id its hooks carry from here")
	_, stillRunning := c.st.RunningTurn()
	assert.False(t, stillRunning)
}

func TestOpenProviderTurn_ARetryAfterTheTurnEndedOpensNothing(t *testing.T) {
	c := liveChatRows(t)
	c.typed("R1")
	c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-1"}, hooksSource())
	again := hooksSource()
	again.Prompt = Prompt{Text: "R1", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookUserPrompt, TurnID: "pt-1"}, again)

	assert.Empty(t, rows)
}

func TestRegression_OpenProviderTurn_ATypedPromptNamingAnEndedTurnsOwnEndId(t *testing.T) {
	c := liveChatRows(t)
	c.typed("R1")
	c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-1"}, hooksSource())
	c.commit(crowbarPrompt(t, "req-2", "R2", ledger.DeliveryType))
	stale := hooksSource()
	stale.Prompt = Prompt{Text: "R2", Origin: ledger.OriginProvider}
	c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookUserPrompt, TurnID: "pt-1"}, stale)
	c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-2"}, hooksSource())
	c.commit(crowbarPrompt(t, "req-3", "R3", ledger.DeliveryType))
	stale3 := hooksSource()
	stale3.Prompt = Prompt{Text: "R3", Origin: ledger.OriginProvider}

	rows, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookUserPrompt, TurnID: "pt-2"}, stale3)

	require.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows))
	assert.Empty(t, bodyOf[ledger.TurnStarted](t, rows[0]).ProviderTurnID, "pt-2 is the ended turn's, not this one's")
	running, ok := c.st.RunningTurn()
	require.True(t, ok)

	ended, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-3"}, hooksSource())

	require.NotEmpty(t, ended)
	assert.Equal(t, running.ID, ended[len(ended)-1].TurnID, "its own end, not a turn the ledger never ran")
}

func opensTurns() Source {
	s := hooksSource()
	s.OpensTurn = true
	return s
}

func answerIn(turnID, messageID, text string) engineagents.CanonicalEvent {
	return engineagents.CanonicalEvent{Kind: engineagents.HookMessageDelta, TurnID: turnID, Delta: &engineagents.MessageDelta{
		TurnID: turnID, MessageID: messageID, Index: 0, Final: true, Text: text, Sequenced: true,
	}}
}

func endedTurn(t *testing.T) (*chatRows, string) {
	t.Helper()
	c := liveChatRows(t)
	first := c.typed("count")
	c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-1", Message: "1, 2, 3"}, hooksSource())
	return c, first
}

func TestRegression_Map_AnAnswerUnderATurnIdTheChatNeverHadOpensThatTurn(t *testing.T) {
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

	ended, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-2", Message: "MANGO"}, opensTurns())

	assert.Equal(t, running.ID, ended[len(ended)-1].TurnID)
	_, ok = c.st.RunningTurn()
	assert.False(t, ok)
}

func TestRegression_Map_AnEndUnderATurnIdTheChatNeverHadOpensAndEndsThatTurn(t *testing.T) {
	c, first := endedTurn(t)

	rows, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-2", Message: "MANGO"}, opensTurns())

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

func TestRegression_Map_ALateEventOfAnEndedTurnOpensNothing(t *testing.T) {
	c, first := endedTurn(t)
	c.mapped(answerIn("pt-2", "m2", "MANGO"), opensTurns())
	second, _ := c.st.RunningTurn()

	late, _ := c.mapped(answerIn("pt-1", "m1", "1, 2, 3"), opensTurns())
	stop, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-1", Message: "1, 2, 3"}, opensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(late))
	assert.Equal(t, first, late[0].TurnID, "its own turn's")
	for _, r := range stop {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind)
	}
	running, ok := c.st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, second.ID, running.ID, "the new turn goes on")
}

func TestMap_AnEventUnderAnotherTurnIdWhileATurnRunsIsThatTurns(t *testing.T) {
	c := liveChatRows(t)
	first := c.typed("count")

	rows, _ := c.mapped(answerIn("pt-2", "m2", "MANGO"), opensTurns())
	stop, _ := c.mapped(engineagents.CanonicalEvent{Kind: engineagents.HookTurnStop, TurnID: "pt-9"}, opensTurns())

	require.Equal(t, []ledger.Kind{ledger.KindAssistantText}, kinds(rows))
	assert.Equal(t, first, rows[0].TurnID)
	for _, r := range stop {
		assert.NotEqual(t, ledger.KindTurnStarted, r.Kind)
	}
	running, ok := c.st.RunningTurn()
	require.True(t, ok, "an end naming another turn is late and closes nothing")
	assert.Equal(t, first, running.ID)
}

func TestMap_OnlyAnEventTheDescriptorNamesOpensATurn(t *testing.T) {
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

func queued(c *chatRows, texts ...string) []string {
	ids := make([]string, 0, len(texts))
	for i, text := range texts {
		id := "req-q" + string(rune('1'+i))
		c.commit(crowbarPrompt(c.t, id, text, ledger.DeliveryType))
		ids = append(ids, id)
	}
	return ids
}

func received(text, providerTurnID string) (engineagents.CanonicalEvent, Source) {
	s := hooksSource()
	s.Prompt = Prompt{Text: text, Origin: ledger.OriginProvider}
	return engineagents.CanonicalEvent{Kind: engineagents.HookUserPrompt, TurnID: providerTurnID}, s
}

func settledOf(t *testing.T, rows []ledger.Row) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, r := range rows {
		if r.Kind == ledger.KindPromptSettled {
			b := bodyOf[ledger.PromptSettled](t, r)
			out[b.RequestID] = b.Reason
		}
	}
	return out
}

func TestRegression_OpenProviderTurn_QueuedPromptsTheCLIJoinsIntoOneAreEachDelivered(t *testing.T) {
	c := liveChatRows(t)
	ids := queued(c, "Say CHERRY.", "Then say MELON.", "Then say PEACH.")

	rows, _ := c.mapped(received("Say CHERRY.Then say MELON.Then say PEACH.", "pt-9"))

	require.Equal(t, ledger.KindTurnStarted, rows[0].Kind, "no second copy of the words")
	assert.Equal(t, ids[0], bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledger.ReasonJoinedTurn, ids[2]: ledger.ReasonJoinedTurn}, settledOf(t, rows))
	assert.Empty(t, c.st.PendingPrompts())
	for _, id := range ids[1:] {
		p, _ := c.st.Receipt(id)
		assert.True(t, p.Consumed, id)
	}
}

func TestOpenProviderTurn_AJoinedReceiptTakesOnlyThePromptsItHolds(t *testing.T) {
	c := liveChatRows(t)
	ids := queued(c, "Say A.", "Then B.", "Then C.")

	rows, _ := c.mapped(received("Say A.\nThen B.", "pt-9"))

	assert.Equal(t, ids[0], bodyOf[ledger.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledger.ReasonJoinedTurn}, settledOf(t, rows))
	pending := c.st.PendingPrompts()
	require.Len(t, pending, 1, "the last still waits for its own receipt")
	assert.Equal(t, ids[2], pending[0].RequestID)
}

func TestOpenProviderTurn_AJoinedReceiptDuringATurnHandsEachPromptOver(t *testing.T) {
	c := liveChatRows(t)
	c.typed("count")
	ids := queued(c, "Then MANGO.", "Then KIWI.")

	rows, _ := c.mapped(received("Then MANGO.Then KIWI.", "pt-1"))

	assert.Equal(t, map[string]string{ids[0]: ledger.ReasonJoinedTurn, ids[1]: ledger.ReasonJoinedTurn}, settledOf(t, rows))
	assert.Empty(t, c.st.PendingPrompts())
}
