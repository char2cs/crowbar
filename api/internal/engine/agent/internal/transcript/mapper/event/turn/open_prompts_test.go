package turn_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
)

func TestRegression_OpenProviderTurn_QueuedPromptsTheCLIJoinsIntoOneAreEachDelivered(
	t *testing.T,
) {
	c := LiveChatRows(t)
	ids := Queued(c, "Say CHERRY.", "Then say MELON.", "Then say PEACH.")

	rows, _ := c.Mapped(Received("Say CHERRY.Then say MELON.Then say PEACH.", "pt-9"))

	require.Equal(t, modelledger.KindTurnStarted, rows[0].Kind, "no second copy of the words")
	assert.Equal(t, ids[0], BodyOf[session.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledgerprompt.ReasonJoinedTurn, ids[2]: ledgerprompt.ReasonJoinedTurn}, SettledOf(t, rows))
	assert.Empty(t, c.St.PendingPrompts())
	for _, id := range ids[1:] {
		p, _ := c.St.Receipt(id)
		assert.True(t, p.Consumed, id)
	}
}

func TestRegression_OpenProviderTurn_AMessageTheCLIRespacedIsTheOneThatWasSent(
	t *testing.T,
) {
	tests := []struct {
		name  string
		sent  string
		heard string
	}{
		{"a tab it turned into spaces", "if x:\n\treturn", "if x:\n    return"},
		{"a space it was typed with", "!ls", " !ls"},
		{"a new line it was typed with", "/usr/bin/env is a path", "/usr/bin/env is a path\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := LiveChatRows(t)
			c.Typed("count")
			ids := Queued(c, tc.sent)

			rows, _ := c.Mapped(Received(tc.heard, "pt-1"))

			assert.Equal(t, map[string]string{ids[0]: ledgerprompt.ReasonJoinedTurn}, SettledOf(t, rows))
			assert.Empty(t, c.St.PendingPrompts())
		})
	}
}

func TestRegression_OpenProviderTurn_AMessageTheCLIAnnouncesAgainIsNotRecordedTwice(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("count")
	ids := Queued(c, "one", "/context", "a\tb", "three")
	for _, heard := range []string{"one", "a    b", "three"} {
		c.Mapped(Received(heard, "pt-1"))
	}
	require.Len(t, c.St.PendingPrompts(), 1)

	for i, heard := range []string{"a    b", "three"} {
		ev, src := Received(heard, "pt-"+heard)
		src.Command = func(text string) bool { return strings.HasPrefix(text, "/") }
		rows, _ := c.Mapped(ev, src)

		assert.NotContains(t, Kinds(rows), modelledger.KindUserMessage)
		opened, ok := c.St.RunningTurn()
		require.True(t, ok)
		assert.Equal(t, ids[i+2], opened.RequestID)
	}
	ran, _ := c.St.Receipt(ids[1])
	assert.True(t, ran.Consumed, "the command ahead of them has run")
	assert.Equal(t, ledgerprompt.ReasonProviderBuiltin, ran.Reason)
}

func TestRegression_OpenProviderTurn_AMessageTypedAsATurnEndsKeepsItsTurnWhenAnotherJoins(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("count")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"}, HooksSource())
	ids := Queued(c, "right at the end", "and one more")
	c.Mapped(Received("right at the end", "pt-1"))
	opened, ok := c.St.RunningTurn()
	require.True(t, ok)
	require.Equal(t, ids[0], opened.RequestID)

	rows, _ := c.Mapped(Received("and one more", "pt-2"))

	still, ok := c.St.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, opened.ID, still.ID)
	assert.Equal(t, map[string]string{ids[1]: ledgerprompt.ReasonJoinedTurn}, SettledOf(t, rows))
}

func TestRegression_UnannouncedTurn_ACLIThatMovesOnToWhatItWasHandedEndsTheTurnItLeft(
	t *testing.T,
) {
	said := canonical.Event{Kind: canonical.HookMessageDelta, TurnID: "pt-2", Delta: &canonical.MessageDelta{TurnID: "pt-2", MessageID: "m-1", Final: true, Text: "MIKE"}}
	stopped := canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-2", Message: "MIKE"}
	for name, events := range map[string][]canonical.Event{"speaking first": {said, stopped}, "only stopping": {stopped}} {
		t.Run(name, func(t *testing.T) {
			c := LiveChatRows(t)
			left := c.Typed("tell a story")
			Queued(c, "say MIKE")
			c.Mapped(Received("say MIKE", "pt-1"))

			c.Reported(events...)

			_, running := c.St.RunningTurn()
			assert.False(t, running)
			last, _ := c.St.LastTurn()
			assert.NotEqual(t, left, last.ID)
			assert.Equal(t, "pt-2", last.ProviderTurnID)
			_, spoke := c.St.LastMessage(last.ID)
			assert.True(t, spoke, "the answer sits in the turn that gave it")
		})
	}
}

func TestRegression_UnannouncedTurn_ACLIThatMovesOnFromAMessageItJustTookEndsItsTurn(
	t *testing.T,
) {
	src := HooksSource()
	src.OpensTurn = true
	c := LiveChatRows(t)
	c.Typed("tell a story")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"}, src)
	Queued(c, "say NOVEMBER")
	c.Mapped(Received("say NOVEMBER", "pt-2"))

	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-3", Message: "NOVEMBER"}, src)

	_, running := c.St.RunningTurn()
	assert.False(t, running)
	last, _ := c.St.LastTurn()
	assert.Equal(t, "pt-3", last.ProviderTurnID)
}

func TestUnannouncedTurn_AnotherTurnsEventLeavesARunningTurnThatWasHandedNothing(
	t *testing.T,
) {
	src := HooksSource()
	src.OpensTurn = true
	c := LiveChatRows(t)
	left := c.Typed("tell a story")

	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-2"}, src)

	still, running := c.St.RunningTurn()
	assert.True(t, running)
	assert.Equal(t, left, still.ID)
}

func TestRegression_OpenProviderTurn_ACommandAnotherMessageOvertookHasRun(
	t *testing.T,
) {
	c := LiveChatRows(t)
	ids := Queued(c, "/context", "hello")
	ev, src := Received("typed by a person", "pt-2")
	src.Command = func(text string) bool { return strings.HasPrefix(text, "/") }

	rows, _ := c.Mapped(ev, src)

	assert.Equal(t, map[string]string{ids[0]: ledgerprompt.ReasonProviderBuiltin, ids[1]: ledgerprompt.ReasonNotAcknowledged}, SettledOf(t, rows))
}

func TestOpenProviderTurn_AJoinedReceiptTakesOnlyThePromptsItHolds(
	t *testing.T,
) {
	c := LiveChatRows(t)
	ids := Queued(c, "Say A.", "Then B.", "Then C.")

	rows, _ := c.Mapped(Received("Say A.\nThen B.", "pt-9"))

	assert.Equal(t, ids[0], BodyOf[session.TurnStarted](t, rows[0]).RequestID)
	assert.Equal(t, map[string]string{ids[1]: ledgerprompt.ReasonJoinedTurn}, SettledOf(t, rows))
	pending := c.St.PendingPrompts()
	require.Len(t, pending, 1, "the last still waits for its own receipt")
	assert.Equal(t, ids[2], pending[0].RequestID)
}

func TestOpenProviderTurn_AJoinedReceiptDuringATurnHandsEachPromptOver(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("count")
	ids := Queued(c, "Then MANGO.", "Then KIWI.")

	rows, _ := c.Mapped(Received("Then MANGO.Then KIWI.", "pt-1"))

	assert.Equal(t, map[string]string{ids[0]: ledgerprompt.ReasonJoinedTurn, ids[1]: ledgerprompt.ReasonJoinedTurn}, SettledOf(t, rows))
	assert.Empty(t, c.St.PendingPrompts())
}

const (
	TestChat   = "chat-1"
	TestRunner = "run-1"
)

func At0() time.Time {
	return time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
}

type ChatRows struct {
	T  *testing.T
	St modelledger.State
}

func NewChatRows(
	t *testing.T,
	rows ...modelledger.Row,
) (
	c *ChatRows,
) {
	t.Helper()
	c = &ChatRows{T: t, St: ledger.Fold(TestChat, nil)}
	c.Commit(rows...)
	return c
}

func LiveChatRows(
	t *testing.T,
) *ChatRows {
	t.Helper()
	return NewChatRows(t, Row(t, modelledger.KindRunnerStarted, "", "", runner.Started{RunnerID: "run-1", Provider: "p1"}))
}

func (c *ChatRows) Commit(
	rows ...modelledger.Row,
) {
	for _, r := range rows {
		r.ChatID, r.Seq = TestChat, c.St.Head()+1
		r.At = At0().Add(time.Duration(r.Seq) * time.Second)
		c.St.Apply(r)
	}
}

func (c *ChatRows) Mapped(
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
) {
	c.T.Helper()
	rows, fx, err := mapper.Map(c.St, ev, src, ingest.Refs{})
	require.NoError(c.T, err)
	c.Commit(rows...)
	return rows, fx
}

func (c *ChatRows) Reported(
	events ...canonical.Event,
) {
	c.T.Helper()
	src := HooksSource()
	src.OpensTurn = true
	for _, ev := range events {
		c.Mapped(ev, src)
	}
}

func (c *ChatRows) Typed(
	text string,
) string {
	c.T.Helper()
	s := HooksSource()
	s.Prompt = ingest.Prompt{Text: text, Origin: ledgerprompt.OriginProvider}
	c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1"}, s)
	turn, ok := c.St.RunningTurn()
	require.True(c.T, ok)
	return turn.ID
}

func HooksSource() ingest.Source {
	return ingest.Source{RunnerID: "run-1", Provider: "p1", Held: true, Answerable: true, Channel: model.ChannelHooks}
}

func Row[B any](
	t *testing.T,
	kind modelledger.Kind,
	turnID string,
	scope string,
	body B,
) modelledger.Row {
	t.Helper()
	r, err := modelledger.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func Kinds(
	rows []modelledger.Row,
) (
	out []modelledger.Kind,
) {
	out = make([]modelledger.Kind, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Kind)
	}
	return out
}

func BodyOf[B any](
	t *testing.T,
	r modelledger.Row,
) (
	body B,
) {
	t.Helper()
	body, err := modelledger.DecodeBody[B](r)
	require.NoError(t, err)
	return body
}

func CrowbarPrompt(
	t *testing.T,
	requestID string,
	text string,
	delivery string,
) modelledger.Row {
	t.Helper()
	return Row(t, modelledger.KindUserMessage, "T-"+requestID, "", prompt.UserMessage{
		RequestID: requestID, Text: text, Origin: prompt.OriginCrowbar, Delivery: delivery, RunnerID: "run-1",
	})
}

func ToolEvent(
	kind string,
	id string,
	name string,
) canonical.Event {
	return canonical.Event{Kind: kind, Tool: &tool.Event{ID: id, Name: name}}
}

func BackgroundCall(
	id string,
	shell string,
) canonical.Event {
	ev := ToolEvent(canonical.HookToolPost, id, "run")
	ev.Tool.Kind, ev.Tool.Target, ev.Tool.Title, ev.Tool.SpawnsShell = "execute", "npm run dev", "Dev server", shell
	return ev
}

func ShellEnded(
	id string,
	status string,
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookUserPrompt, Shells: []canonical.ShellEvent{{ID: id, Status: status}},
	}
}

func ShellRowsOf(
	t *testing.T,
	rows []modelledger.Row,
) (
	out []session.ShellBody,
) {
	t.Helper()
	for _, r := range rows {
		if r.Kind == modelledger.KindShell {
			out = append(out, BodyOf[session.ShellBody](t, r))
		}
	}
	return out
}

func DelegatedCall(
	id string,
	shell string,
) canonical.Event {
	ev := BackgroundCall(id, shell)
	ev.Subagent = &subagent.Event{ID: "A"}
	return ev
}

func StopReporting(
	running ...string,
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookTurnStop, Tasks: &subagent.TaskReport{Running: running},
	}
}

func CommandPre() canonical.Event {
	ev := ToolEvent(canonical.HookToolPre, "item-1", "commandExecution")
	ev.Tool.Kind, ev.Tool.Target, ev.Tool.Cwd, ev.Tool.ShellRef = "execute", "npm run dev", "/work", "10527"
	return ev
}

func TerminalInput(
	id string,
	ref string,
) canonical.Event {
	return canonical.Event{Kind: canonical.HookTerminalInput, Tool: &tool.Event{ID: id, ShellRef: ref}}
}

func SpawnCall(
	kind string,
	scope string,
) canonical.Event {
	ev := ToolEvent(kind, "call-1", "Agent")
	ev.Tool.Kind, ev.Tool.SpawnsScope, ev.Tool.Title = ledgertool.KindSubagent, scope, "Read a.txt"
	return ev
}

func OpensTurns() ingest.Source {
	s := HooksSource()
	s.OpensTurn = true
	return s
}

func AnswerIn(
	turnID string,
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: canonical.HookMessageDelta, TurnID: turnID, Delta: &canonical.MessageDelta{
		TurnID: turnID, MessageID: messageID, Index: 0, Final: true, Text: text, Sequenced: true,
	}}
}

func EndedTurn(
	t *testing.T,
) (
	*ChatRows,
	string,
) {
	t.Helper()
	c := LiveChatRows(t)
	first := c.Typed("count")
	c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1", Message: "1, 2, 3"}, HooksSource())
	return c, first
}

func Queued(
	c *ChatRows,
	texts ...string,
) (
	ids []string,
) {
	for i, text := range texts {
		id := "req-q" + string(rune('1'+i))
		c.Commit(CrowbarPrompt(c.T, id, text, prompt.DeliveryType))
		ids = append(ids, id)
	}
	return ids
}

func Received(
	text string,
	providerTurnID string,
) (
	canonical.Event,
	ingest.Source,
) {
	s := HooksSource()
	s.Prompt = ingest.Prompt{Text: text, Origin: ledgerprompt.OriginProvider}
	return canonical.Event{Kind: canonical.HookUserPrompt, TurnID: providerTurnID}, s
}

func SettledOf(
	t *testing.T,
	rows []modelledger.Row,
) (
	out map[string]string,
) {
	t.Helper()
	out = map[string]string{}
	for _, r := range rows {
		if r.Kind == ledgerrow.KindPromptSettled {
			b := BodyOf[ledgerprompt.Settled](t, r)
			out[b.RequestID] = b.Reason
		}
	}
	return out
}

func StartedTool(
	t *testing.T,
	toolEvent *tool.Event,
) session.ToolCall {
	t.Helper()
	c := LiveChatRows(t)
	c.Typed("go")
	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPre, Tool: toolEvent}, HooksSource())
	return BodyOf[session.ToolCall](t, rows[0])
}
