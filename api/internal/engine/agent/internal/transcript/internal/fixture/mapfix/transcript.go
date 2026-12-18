package mapfix

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

func At0() time.Time {
	return time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
}

type ChatRows struct {
	T  *testing.T
	St ledger.State
}

func NewChatRows(
	t *testing.T,
	rows ...ledger.Row,
) (
	c *ChatRows,
) {
	t.Helper()
	c = &ChatRows{T: t, St: ledger.Fold(draftfix.TestChat, nil)}
	c.Commit(rows...)
	return c
}

func LiveChatRows(
	t *testing.T,
) *ChatRows {
	t.Helper()
	return NewChatRows(t, Row(t, ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: "run-1", Provider: "p1"}))
}

func (c *ChatRows) Commit(
	rows ...ledger.Row,
) {
	for _, r := range rows {
		r.ChatID, r.Seq = draftfix.TestChat, c.St.Head()+1
		r.At = At0().Add(time.Duration(r.Seq) * time.Second)
		c.St.Apply(r)
	}
}

func (c *ChatRows) Mapped(
	ev model.CanonicalEvent,
	src row.Source,
) (
	[]ledger.Row,
	row.Effects,
) {
	c.T.Helper()
	rows, fx, err := transcript.Map(c.St, ev, src, payload.Refs{})
	require.NoError(c.T, err)
	c.Commit(rows...)
	return rows, fx
}

func (c *ChatRows) Typed(
	text string,
) string {
	c.T.Helper()
	s := HooksSource()
	s.Prompt = row.Prompt{Text: text, Origin: ledger.OriginProvider}
	c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1"}, s)
	turn, ok := c.St.RunningTurn()
	require.True(c.T, ok)
	return turn.ID
}

func HooksSource() row.Source {
	return row.Source{RunnerID: "run-1", Provider: "p1", Held: true, Answerable: true, Channel: model.ChannelHooks}
}

func Row[B any](
	t *testing.T,
	kind ledger.Kind,
	turnID string,
	scope string,
	body B,
) ledger.Row {
	t.Helper()
	r, err := ledger.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func Kinds(
	rows []ledger.Row,
) (
	out []ledger.Kind,
) {
	out = make([]ledger.Kind, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Kind)
	}
	return out
}

func BodyOf[B any](
	t *testing.T,
	r ledger.Row,
) (
	body B,
) {
	t.Helper()
	body, err := ledger.DecodeBody[B](r)
	require.NoError(t, err)
	return body
}

func CrowbarPrompt(
	t *testing.T,
	requestID string,
	text string,
	delivery string,
) ledger.Row {
	t.Helper()
	return Row(t, ledger.KindUserMessage, "T-"+requestID, "", ledger.UserMessage{
		RequestID: requestID, Text: text, Origin: ledger.OriginCrowbar, Delivery: delivery, RunnerID: "run-1",
	})
}

func Delta(
	kind string,
	messageID string,
	text string,
) model.CanonicalEvent {
	return model.CanonicalEvent{Kind: kind, Delta: &model.MessageDelta{MessageID: messageID, Text: text}}
}

func Chunk(
	messageID string,
	text string,
) model.CanonicalEvent {
	return model.CanonicalEvent{Kind: model.HookMessageDelta, Delta: &model.MessageDelta{
		MessageID: messageID, Sequenced: true, Text: text,
	}}
}

func FinalChunk(
	kind string,
	messageID string,
	text string,
) model.CanonicalEvent {
	return model.CanonicalEvent{Kind: kind, Delta: &model.MessageDelta{
		MessageID: messageID, Sequenced: true, Final: true, Text: text,
	}}
}

func ToolEvent(
	kind string,
	id string,
	name string,
) model.CanonicalEvent {
	return model.CanonicalEvent{Kind: kind, Tool: &model.ToolEvent{ID: id, Name: name}}
}

func Answer(
	messageID string,
	text string,
) model.CanonicalEvent {
	return Delta(model.HookMessageDelta, messageID, text)
}

func Permission(
	choice model.ChoicePrompt,
) model.CanonicalEvent {
	return model.CanonicalEvent{Kind: model.HookPermission, Choice: &choice}
}

func BackgroundCall(
	id string,
	shell string,
) model.CanonicalEvent {
	ev := ToolEvent(model.HookToolPost, id, "run")
	ev.Tool.Kind, ev.Tool.Target, ev.Tool.Title, ev.Tool.SpawnsShell = "execute", "npm run dev", "Dev server", shell
	return ev
}

func ShellEnded(
	id string,
	status string,
) model.CanonicalEvent {
	return model.CanonicalEvent{
		Kind: model.HookUserPrompt, Shells: []model.ShellEvent{{ID: id, Status: status}},
	}
}

func ShellRowsOf(
	t *testing.T,
	rows []ledger.Row,
) (
	out []ledger.ShellBody,
) {
	t.Helper()
	for _, r := range rows {
		if r.Kind == ledger.KindShell {
			out = append(out, BodyOf[ledger.ShellBody](t, r))
		}
	}
	return out
}

func DelegatedCall(
	id string,
	shell string,
) model.CanonicalEvent {
	ev := BackgroundCall(id, shell)
	ev.Subagent = &model.SubagentEvent{ID: "A"}
	return ev
}

func StopReporting(
	running ...string,
) model.CanonicalEvent {
	return model.CanonicalEvent{
		Kind: model.HookTurnStop, Tasks: &model.TaskReport{Running: running},
	}
}

func CommandPre() model.CanonicalEvent {
	ev := ToolEvent(model.HookToolPre, "item-1", "commandExecution")
	ev.Tool.Kind, ev.Tool.Target, ev.Tool.Cwd, ev.Tool.ShellRef = "execute", "npm run dev", "/work", "10527"
	return ev
}

func TerminalInput(
	id string,
	ref string,
) model.CanonicalEvent {
	return model.CanonicalEvent{Kind: model.HookTerminalInput, Tool: &model.ToolEvent{ID: id, ShellRef: ref}}
}

func SpawnCall(
	kind string,
	scope string,
) model.CanonicalEvent {
	ev := ToolEvent(kind, "call-1", "Agent")
	ev.Tool.Kind, ev.Tool.SpawnsScope, ev.Tool.Title = ledger.ToolKindSubagent, scope, "Read a.txt"
	return ev
}

func NestedChat(
	t *testing.T,
) (
	*ChatRows,
	string,
) {
	t.Helper()
	c := LiveChatRows(t)
	turnID := c.Typed("delegate")
	spawn := ToolEvent(model.HookToolPost, "spawn-1", "spawn")
	spawn.Tool.Kind, spawn.Tool.SpawnsScope = ledger.ToolKindSubagent, "child"
	c.Mapped(spawn, HooksSource())
	require.True(t, c.St.ScopeOpen("child"))
	return c, turnID
}

func NestedSource() row.Source {
	s := HooksSource()
	s.Scope = "child"
	return s
}

func OpensTurns() row.Source {
	s := HooksSource()
	s.OpensTurn = true
	return s
}

func AnswerIn(
	turnID string,
	messageID string,
	text string,
) model.CanonicalEvent {
	return model.CanonicalEvent{Kind: model.HookMessageDelta, TurnID: turnID, Delta: &model.MessageDelta{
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
	c.Mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1", Message: "1, 2, 3"}, HooksSource())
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
		c.Commit(CrowbarPrompt(c.T, id, text, ledger.DeliveryType))
		ids = append(ids, id)
	}
	return ids
}

func Received(
	text string,
	providerTurnID string,
) (
	model.CanonicalEvent,
	row.Source,
) {
	s := HooksSource()
	s.Prompt = row.Prompt{Text: text, Origin: ledger.OriginProvider}
	return model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: providerTurnID}, s
}

func SettledOf(
	t *testing.T,
	rows []ledger.Row,
) (
	out map[string]string,
) {
	t.Helper()
	out = map[string]string{}
	for _, r := range rows {
		if r.Kind == ledger.KindPromptSettled {
			b := BodyOf[ledger.PromptSettled](t, r)
			out[b.RequestID] = b.Reason
		}
	}
	return out
}
