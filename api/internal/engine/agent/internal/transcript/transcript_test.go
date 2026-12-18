package transcript_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func at0() time.Time {
	return time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
}

type chatRows struct {
	t  *testing.T
	st ledger.State
}

func newChatRows(
	t *testing.T,
	rows ...ledger.Row,
) (
	c *chatRows,
) {
	t.Helper()
	c = &chatRows{t: t, st: ledger.Fold(testChat, nil)}
	c.commit(rows...)
	return c
}

func liveChatRows(
	t *testing.T,
) *chatRows {
	t.Helper()
	return newChatRows(t, row(t, ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: "run-1", Provider: "p1"}))
}

func (c *chatRows) commit(
	rows ...ledger.Row,
) {
	for _, r := range rows {
		r.ChatID, r.Seq = testChat, c.st.Head()+1
		r.At = at0().Add(time.Duration(r.Seq) * time.Second)
		c.st.Apply(r)
	}
}

func (c *chatRows) mapped(
	ev canonical.Event,
	src transcript.RowSource,
) (
	[]ledger.Row,
	transcript.RowEffects,
) {
	c.t.Helper()
	rows, fx, err := transcript.Map(c.st, ev, src, transcript.PayloadRefs{})
	require.NoError(c.t, err)
	c.commit(rows...)
	return rows, fx
}

func (c *chatRows) typed(
	text string,
) string {
	c.t.Helper()
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: text, Origin: ledger.OriginProvider}
	c.mapped(canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1"}, s)
	turn, ok := c.st.RunningTurn()
	require.True(c.t, ok)
	return turn.ID
}

func hooksSource() transcript.RowSource {
	return transcript.RowSource{RunnerID: "run-1", Provider: "p1", Held: true, Answerable: true, Channel: session.ChannelHooks}
}

func row[B any](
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

func kinds(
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

func bodyOf[B any](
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

func crowbarPrompt(
	t *testing.T,
	requestID string,
	text string,
	delivery string,
) ledger.Row {
	t.Helper()
	return row(t, ledger.KindUserMessage, "T-"+requestID, "", ledger.UserMessage{
		RequestID: requestID, Text: text, Origin: ledger.OriginCrowbar, Delivery: delivery, RunnerID: "run-1",
	})
}

func delta(
	kind string,
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: kind, Delta: &canonical.MessageDelta{MessageID: messageID, Text: text}}
}

func chunk(
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: hook.MessageDelta, Delta: &canonical.MessageDelta{
		MessageID: messageID, Sequenced: true, Text: text,
	}}
}

func finalChunk(
	kind string,
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: kind, Delta: &canonical.MessageDelta{
		MessageID: messageID, Sequenced: true, Final: true, Text: text,
	}}
}

func toolEvent(
	kind string,
	id string,
	name string,
) canonical.Event {
	return canonical.Event{Kind: kind, Tool: &tool.Event{ID: id, Name: name}}
}

func recordedRows(
	t *testing.T,
	name string,
) (
	rows []ledger.Row,
) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "live3", name))
	require.NoError(t, err)
	for line := range strings.Lines(string(raw)) {
		_, frame, _ := strings.Cut(line, " ")
		var f recordedFrame
		if json.Unmarshal([]byte(frame), &f) == nil && f.Type == "row" {
			rows = append(rows, f.Row)
		}
	}
	return rows
}

type recordedFrame struct {
	Type string     `json:"type"`
	Row  ledger.Row `json:"row"`
}

func replay(
	t *testing.T,
	recorded []ledger.Row,
) (
	out []ledger.Row,
) {
	t.Helper()
	c := newChatRows(t)
	var spoken []ledger.Row
	for _, r := range recorded {
		var decided []ledger.Row
		decided, spoken = replayRow(t, c, r, spoken)
		out = append(out, decided...)
	}
	return out
}

func replayRow(
	t *testing.T,
	c *chatRows,
	r ledger.Row,
	spoken []ledger.Row,
) (
	decided []ledger.Row,
	rest []ledger.Row,
) {
	t.Helper()
	turn, _ := c.st.LastTurn()
	text, _ := ledger.DecodeBody[ledger.AssistantText](r)
	end, _ := ledger.DecodeBody[ledger.TurnEnded](r)
	whole := r.Kind == ledger.KindAssistantText && text.Index == ledger.IndexComplete
	switch {
	case whole && text.Phase != "":
		return replayEvent(t, c, canonical.Event{Kind: hook.MessageComplete, Complete: &canonical.MessageComplete{
			TurnID: turn.ProviderTurnID, MessageID: text.MessageID, Text: text.Text, Phase: text.Phase,
		}}, transcript.RowSource{RunnerID: turn.RunnerID}), nil
	case r.Kind == ledger.KindReasoning || whole:
		return nil, append(spoken, r)
	case r.Kind == ledger.KindTurnEnded && (end.Reason == "" || end.Reason == ledger.ReasonProviderIdle):
		ev, src := recordedEnd(t, c.st, r.TurnID, end, spoken)
		return replayEvent(t, c, ev, src), nil
	}
	c.commit(append(spoken, r)...)
	return append(spoken, r), nil
}

func replayEvent(
	t *testing.T,
	c *chatRows,
	ev canonical.Event,
	src transcript.RowSource,
) (
	rows []ledger.Row,
) {
	t.Helper()
	rows, _, err := transcript.Map(c.st, ev, src, transcript.PayloadRefs{})
	require.NoError(t, err)
	c.commit(rows...)
	return rows
}

func recordedEnd(
	t *testing.T,
	st ledger.State,
	turnID string,
	end ledger.TurnEnded,
	spoken []ledger.Row,
) (
	ev canonical.Event,
	src transcript.RowSource,
) {
	t.Helper()
	turn, _ := st.LastTurn()
	last, _ := st.LastMessage(turnID)
	status := map[string]string{"done": "completed", "interrupted": "interrupted"}[end.Status]
	ev = canonical.Event{Kind: hook.TurnStop, TurnID: turn.ProviderTurnID, Effort: end.Effort, TurnStatus: status}
	if end.Reason == ledger.ReasonProviderIdle {
		ev = canonical.Event{Kind: hook.Idle}
	}
	src = transcript.RowSource{RunnerID: end.RunnerID}
	for _, r := range spoken {
		text := bodyOf[ledger.AssistantText](t, r)
		switch {
		case r.Kind == ledger.KindReasoning:
			src.Live.Reasoning = append(src.Live.Reasoning, transcript.RowDraftText{TurnID: turnID, Text: text.Text})
		case text.MessageID == last || text.MessageID == ledger.ReplyID(turnID):
			ev.Message = text.Text
		default:
			src.Live.Answers = append(src.Live.Answers, transcript.RowDraftText{TurnID: turnID, ID: text.MessageID, Text: text.Text})
		}
	}
	return ev, src
}

func answer(
	messageID string,
	text string,
) canonical.Event {
	return delta(hook.MessageDelta, messageID, text)
}

func permission(
	choice modelchoice.Prompt,
) canonical.Event {
	return canonical.Event{Kind: hook.Permission, Choice: &choice}
}

func backgroundCall(
	id string,
	shell string,
) canonical.Event {
	ev := toolEvent(hook.ToolPost, id, "run")
	ev.Tool.Kind, ev.Tool.Target, ev.Tool.Title, ev.Tool.SpawnsShell = "execute", "npm run dev", "Dev server", shell
	return ev
}

func shellEnded(
	id string,
	status string,
) canonical.Event {
	return canonical.Event{
		Kind: hook.UserPrompt, Shells: []canonical.ShellEvent{{ID: id, Status: status}},
	}
}

func shellRowsOf(
	t *testing.T,
	rows []ledger.Row,
) (
	out []ledger.ShellBody,
) {
	t.Helper()
	for _, r := range rows {
		if r.Kind == ledger.KindShell {
			out = append(out, bodyOf[ledger.ShellBody](t, r))
		}
	}
	return out
}

func delegatedCall(
	id string,
	shell string,
) canonical.Event {
	ev := backgroundCall(id, shell)
	ev.Subagent = &subagent.Event{ID: "A"}
	return ev
}

func stopReporting(
	running ...string,
) canonical.Event {
	return canonical.Event{
		Kind: hook.TurnStop, Tasks: &subagent.TaskReport{Running: running},
	}
}

func commandPre() canonical.Event {
	ev := toolEvent(hook.ToolPre, "item-1", "commandExecution")
	ev.Tool.Kind, ev.Tool.Target, ev.Tool.Cwd, ev.Tool.ShellRef = "execute", "npm run dev", "/work", "10527"
	return ev
}

func terminalInput(
	id string,
	ref string,
) canonical.Event {
	return canonical.Event{Kind: hook.TerminalInput, Tool: &tool.Event{ID: id, ShellRef: ref}}
}

func spawnCall(
	kind string,
	scope string,
) canonical.Event {
	ev := toolEvent(kind, "call-1", "Agent")
	ev.Tool.Kind, ev.Tool.SpawnsScope, ev.Tool.Title = ledger.ToolKindSubagent, scope, "Read a.txt"
	return ev
}

func nestedChat(
	t *testing.T,
) (
	*chatRows,
	string,
) {
	t.Helper()
	c := liveChatRows(t)
	turnID := c.typed("delegate")
	spawn := toolEvent(hook.ToolPost, "spawn-1", "spawn")
	spawn.Tool.Kind, spawn.Tool.SpawnsScope = ledger.ToolKindSubagent, "child"
	c.mapped(spawn, hooksSource())
	require.True(t, c.st.ScopeOpen("child"))
	return c, turnID
}

func nestedSource() transcript.RowSource {
	s := hooksSource()
	s.Scope = "child"
	return s
}

func opensTurns() transcript.RowSource {
	s := hooksSource()
	s.OpensTurn = true
	return s
}

func answerIn(
	turnID string,
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: hook.MessageDelta, TurnID: turnID, Delta: &canonical.MessageDelta{
		TurnID: turnID, MessageID: messageID, Index: 0, Final: true, Text: text, Sequenced: true,
	}}
}

func endedTurn(
	t *testing.T,
) (
	*chatRows,
	string,
) {
	t.Helper()
	c := liveChatRows(t)
	first := c.typed("count")
	c.mapped(canonical.Event{Kind: hook.TurnStop, TurnID: "pt-1", Message: "1, 2, 3"}, hooksSource())
	return c, first
}

func queued(
	c *chatRows,
	texts ...string,
) (
	ids []string,
) {
	for i, text := range texts {
		id := "req-q" + string(rune('1'+i))
		c.commit(crowbarPrompt(c.t, id, text, ledger.DeliveryType))
		ids = append(ids, id)
	}
	return ids
}

func received(
	text string,
	providerTurnID string,
) (
	canonical.Event,
	transcript.RowSource,
) {
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: text, Origin: ledger.OriginProvider}
	return canonical.Event{Kind: hook.UserPrompt, TurnID: providerTurnID}, s
}

func settledOf(
	t *testing.T,
	rows []ledger.Row,
) (
	out map[string]string,
) {
	t.Helper()
	out = map[string]string{}
	for _, r := range rows {
		if r.Kind == ledger.KindPromptSettled {
			b := bodyOf[ledger.PromptSettled](t, r)
			out[b.RequestID] = b.Reason
		}
	}
	return out
}

func TestMap_ARecordedRunClosesEachTurnOnceAndSaysEachMessageOnce(
	t *testing.T,
) {
	for _, feed := range []string{"feed-codex-pre-unix.txt", "feed-claude1.txt"} {
		t.Run(feed, func(
			t *testing.T,
		) {
			assertRecordedRun(t, recordedRows(t, feed))
		})
	}
}

type runCounts struct {
	ends   map[string]int
	wholes map[string]int
	said   map[string]struct{}
}

func countRun(
	rows []ledger.Row,
) (
	counts runCounts,
) {
	counts = runCounts{ends: map[string]int{}, wholes: map[string]int{}, said: map[string]struct{}{}}
	for _, r := range rows {
		text, _ := ledger.DecodeBody[ledger.AssistantText](r)
		if r.Kind == ledger.KindTurnEnded || r.Kind == ledger.KindTurnFailed {
			counts.ends[r.TurnID]++
		}
		if r.Kind == ledger.KindAssistantText && text.Index == ledger.IndexComplete {
			counts.wholes[text.MessageID]++
			counts.said[text.Text] = struct{}{}
		}
	}
	return counts
}

func assertRecordedRun(
	t *testing.T,
	recorded []ledger.Row,
) {
	t.Helper()
	replayed, original := countRun(replay(t, recorded)), countRun(recorded)
	require.NotEmpty(t, replayed.ends)
	for turnID, n := range replayed.ends {
		assert.Equal(t, 1, n, "turn %s closes once", turnID)
	}
	assert.Len(t, replayed.wholes, len(original.wholes), "every message is kept")
	for messageID, n := range replayed.wholes {
		assert.Equal(t, 1, n, "message %s is recorded whole once", messageID)
	}
	assert.Equal(t, original.said, replayed.said, "every text said is kept")
}
