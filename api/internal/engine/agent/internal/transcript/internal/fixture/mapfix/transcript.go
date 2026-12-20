package mapfix

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
	St modelledger.State
}

func NewChatRows(
	t *testing.T,
	rows ...modelledger.Row,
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
	return NewChatRows(t, Row(t, modelledger.KindRunnerStarted, "", "", runner.RunnerStarted{RunnerID: "run-1", Provider: "p1"}))
}

func (c *ChatRows) Commit(
	rows ...modelledger.Row,
) {
	for _, r := range rows {
		r.ChatID, r.Seq = draftfix.TestChat, c.St.Head()+1
		r.At = At0().Add(time.Duration(r.Seq) * time.Second)
		c.St.Apply(r)
	}
}

func (c *ChatRows) Mapped(
	ev canonical.Event,
	src row.Source,
) (
	[]modelledger.Row,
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
	c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1"}, s)
	turn, ok := c.St.RunningTurn()
	require.True(c.T, ok)
	return turn.ID
}

func HooksSource() row.Source {
	return row.Source{RunnerID: "run-1", Provider: "p1", Held: true, Answerable: true, Channel: model.ChannelHooks}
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

func Delta(
	kind string,
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: kind, Delta: &canonical.MessageDelta{MessageID: messageID, Text: text}}
}

func Chunk(
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: canonical.HookMessageDelta, Delta: &canonical.MessageDelta{
		MessageID: messageID, Sequenced: true, Text: text,
	}}
}

func FinalChunk(
	kind string,
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: kind, Delta: &canonical.MessageDelta{
		MessageID: messageID, Sequenced: true, Final: true, Text: text,
	}}
}

func ToolEvent(
	kind string,
	id string,
	name string,
) canonical.Event {
	return canonical.Event{Kind: kind, Tool: &tool.Event{ID: id, Name: name}}
}

func Answer(
	messageID string,
	text string,
) canonical.Event {
	return Delta(canonical.HookMessageDelta, messageID, text)
}

func Permission(
	choice modelchoice.Prompt,
) canonical.Event {
	return canonical.Event{Kind: canonical.HookPermission, Choice: &choice}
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
	spawn := ToolEvent(canonical.HookToolPost, "spawn-1", "spawn")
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
	row.Source,
) {
	s := HooksSource()
	s.Prompt = row.Prompt{Text: text, Origin: ledger.OriginProvider}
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
		if r.Kind == ledger.KindPromptSettled {
			b := BodyOf[ledger.PromptSettled](t, r)
			out[b.RequestID] = b.Reason
		}
	}
	return out
}
