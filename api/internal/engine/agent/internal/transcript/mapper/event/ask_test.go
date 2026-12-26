package event_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
)

func TestMap_AnAskBindsToTheOpenToolOfItsScope(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	c.Mapped(ToolEvent(canonical.HookToolPre, "t1", "Bash"), HooksSource())

	rows, _ := c.Mapped(Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), HooksSource())

	assert.Equal(t, "t1", BodyOf[session.Ask](t, rows[0]).ToolID)
}

func TestMap_AnAskSaysWhichOptionCarriesAReason(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(Permission(modelchoice.Prompt{
		Kind: "tool_permission", ToolName: "Bash",
		Options: []modelchoice.Option{{ID: "allow", Kind: "allow"}, {ID: "deny", Kind: "deny", Reason: true}},
	}), HooksSource())

	assert.JSONEq(t, `[{"id":"allow","kind":"allow"},{"id":"deny","kind":"deny","reason":true}]`,
		string(BodyOf[session.Ask](t, rows[0]).Options))
}

func TestMap_AHeldAskIsAnswerable(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	rows, fx := c.Mapped(Permission(modelchoice.Prompt{
		Kind: "question", PromptID: "p1", Title: "Pick", Question: "which?", Mode: "form", Multi: true,
		Options:   []modelchoice.Option{{ID: "a", Kind: "answer", Label: "A"}},
		Questions: []modelchoice.Question{{ID: "q1", Text: "and?", Options: []modelchoice.Option{{ID: "b"}}}},
		Schema:    []byte(`{"type":"object"}`),
	}), HooksSource())

	ask := BodyOf[session.Ask](t, rows[0])
	assert.True(t, ask.Answerable)
	assert.Equal(t, ask.AskID, fx.HoldAsk)
	assert.Equal(t, "Pick", ask.Title)
	assert.True(t, ask.Multi)
	assert.JSONEq(t, `[{"id":"a","kind":"answer","label":"A"}]`, string(ask.Options))
	assert.JSONEq(t, `[{"id":"q1","text":"and?","options":[{"id":"b","kind":""}]}]`, string(ask.Questions))
	assert.JSONEq(t, `{"type":"object"}`, string(ask.Schema))
}

func TestMap_AnAskCrowbarCannotHoldIsNotAnswerable(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	s := HooksSource()
	s.Answerable = false

	rows, fx := c.Mapped(Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), s)

	assert.False(t, BodyOf[session.Ask](t, rows[0]).Answerable)
	assert.Empty(t, fx.HoldAsk)
	assert.Len(t, c.St.PendingAsks(), 1, "it is still asked, of the CLI's own surface")
}

func TestMap_AnAskIsOpenAndAnswerableExactlyWhenItIsHeld(
	t *testing.T,
) {
	ask := Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"})
	inA := func(
		ev canonical.Event,
	) canonical.Event {
		ev.Subagent = &subagent.Event{ID: "A"}
		return ev
	}
	outlived := func(
		t *testing.T,
	) *ChatRows {
		t.Helper()
		c := LiveChatRows(t)
		c.Typed("go")
		c.Mapped(inA(canonical.Event{Kind: canonical.HookSubagentPre}), HooksSource())
		c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"}, HooksSource())
		return c
	}
	gone := HooksSource()
	gone.RunnerID = "run-gone"
	unheld := HooksSource()
	unheld.Answerable = false
	for name, tc := range map[string]struct {
		chat func(*testing.T) *ChatRows
		Ev   canonical.Event
		src  ingest.Source
		held bool
	}{
		"held outside a turn":         {chat: LiveChatRows, Ev: ask, src: HooksSource(), held: true},
		"held in an outlived scope":   {chat: outlived, Ev: inA(ask), src: HooksSource(), held: true},
		"of a runner past its exit":   {chat: LiveChatRows, Ev: ask, src: gone},
		"unheld outside a turn":       {chat: LiveChatRows, Ev: ask, src: unheld},
		"unheld in an outlived scope": {chat: outlived, Ev: inA(ask), src: unheld},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := tc.chat(t)

			rows, fx := c.Mapped(tc.Ev, tc.src)

			a := BodyOf[session.Ask](t, rows[0])
			assert.Equal(t, tc.held, a.Answerable)
			assert.Equal(t, tc.held, fx.HoldAsk == a.AskID)
			assert.Equal(t, tc.held, len(c.St.PendingAsks()) == 1, "held, it stays open; unheld, nothing waits on it")
		})
	}
}

func TestMap_ARepeatedAskJoinsTheFirst(
	t *testing.T,
) {
	for name, choice := range map[string]modelchoice.Prompt{
		"by tool":      {Kind: "tool_permission", ToolName: "Bash"},
		"by prompt id": {Kind: "tool_permission", PromptID: "p1", ToolName: "Edit"},
		"by question":  {Kind: "question", Question: "which?"},
	} {
		t.Run(name+"/hooks", func(
			t *testing.T,
		) {
			assertRepeatedAsk(t, choice, model.ChannelHooks)
		})
		t.Run(name+"/api", func(
			t *testing.T,
		) {
			assertRepeatedAsk(t, choice, model.ChannelAPI)
		})
	}
}

func assertRepeatedAsk(
	t *testing.T,
	choice modelchoice.Prompt,
	channel model.Channel,
) {
	t.Helper()
	c := LiveChatRows(t)
	c.Typed("go")
	c.Mapped(ToolEvent(canonical.HookToolPre, "t1", "Bash"), HooksSource())
	s := HooksSource()
	s.Channel = channel

	_, first := c.Mapped(Permission(choice), s)
	rows, again := c.Mapped(Permission(choice), s)

	assert.Empty(t, rows)
	assert.Equal(t, first.HoldAsk, again.HoldAsk, "the retry is held on the ask it repeats")
	assert.Len(t, c.St.PendingAsks(), 1)
}

func TestMap_ARepeatOfAnAskNotHeldIsNotHeld(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	s := HooksSource()
	s.Answerable = false
	c.Mapped(Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), s)

	_, fx := c.Mapped(Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), HooksSource())

	assert.Empty(t, fx.HoldAsk)
}

func TestMap_AnAskBindsByToolNameAndCanonicalInput(
	t *testing.T,
) {
	for name, tc := range map[string]struct{ input, want string }{
		"the first call's input":  {`{ "timeout": 5, "command": "ls" }`, "t1"},
		"the second call's input": {`{"command":"pwd"}`, "t2"},
		"no input":                {"", "t2"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Typed("go")
			openBashCall(c, "t1", `{"command":"ls","timeout":5}`)
			openBashCall(c, "t2", `{"command":"pwd"}`)

			rows, _ := c.Mapped(Permission(modelchoice.Prompt{
				Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(tc.input),
			}), HooksSource())

			assert.Equal(t, tc.want, BodyOf[session.Ask](t, rows[0]).ToolID)
		})
	}
}

func openBashCall(
	c *ChatRows,
	id string,
	input string,
) {
	ev := ToolEvent(canonical.HookToolPre, id, "Bash")
	ev.Tool.Input = []byte(input)
	c.Mapped(ev, HooksSource())
}

func TestRegression_AsksOfDifferentInputsNeverJoin(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	c.Mapped(ToolEvent(canonical.HookToolPre, "t1", "Bash"), HooksSource())
	c.Mapped(ToolEvent(canonical.HookToolPre, "t2", "Bash"), HooksSource())
	ask := func(
		command string,
	) canonical.Event {
		return Permission(modelchoice.Prompt{
			Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{"command":"` + command + `"}`),
		})
	}

	_, a := c.Mapped(ask("a"), HooksSource())
	rows, b := c.Mapped(ask("b"), HooksSource())

	require.Len(t, rows, 1, "b is an ask of its own")
	assert.NotEmpty(t, b.HoldAsk)
	assert.NotEqual(t, a.HoldAsk, b.HoldAsk, "each holds its own relay")
	assert.Len(t, c.St.PendingAsks(), 2)
}

func TestMap_AnAskNoOpenCallWasGivenTheInputOfIsReported(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		input   string
		reports bool
	}{
		"another input": {`{"command":"ls","description":"list"}`, true},
		"its input":     {`{"command":"ls"}`, false},
		"no input":      {"", false},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Typed("go")
			pre := ToolEvent(canonical.HookToolPre, "t1", "Bash")
			pre.Tool.Input = []byte(`{"command":"ls"}`)
			c.Mapped(pre, HooksSource())

			rows, fx := c.Mapped(Permission(modelchoice.Prompt{
				Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(tc.input),
			}), HooksSource())

			a := BodyOf[session.Ask](t, rows[0])
			assert.Equal(t, tc.reports, fx.Unbound == a.AskID)
			assert.Equal(t, tc.reports, a.ToolID == "")
		})
	}
	c := LiveChatRows(t)
	c.Typed("go")
	_, fx := c.Mapped(Permission(modelchoice.Prompt{
		Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{"command":"ls"}`),
	}), HooksSource())
	assert.Empty(t, fx.Unbound, "no call of its tool is open")
}

func TestMap_AnAPIAskCrowbarDoesNotHoldIsClosedAsRefused(
	t *testing.T,
) {
	api := func(
		edit func(*ingest.Source),
	) ingest.Source {
		s := HooksSource()
		s.Channel = model.ChannelAPI
		edit(&s)
		return s
	}
	bash := Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"})
	for name, tc := range map[string]struct {
		Ev  canonical.Event
		src ingest.Source
	}{
		"one it cannot hold": {bash, api(func(
			s *ingest.Source,
		) {
			s.Answerable = false
		})},
		"one offering no choice": {canonical.Event{Kind: canonical.HookPermission}, api(func(
			*ingest.Source,
		) {
		})},
		"of a runner past its exit": {bash, api(func(
			s *ingest.Source,
		) {
			s.RunnerID = "run-gone"
		})},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Typed("go")

			rows, fx := c.Mapped(tc.Ev, tc.src)

			require.Equal(t, []modelledger.Kind{modelledger.KindAsk, modelledger.KindAskResolved}, Kinds(rows))
			assert.Equal(t, ledgerask.ResolutionRefused, BodyOf[session.AskResolved](t, rows[1]).Resolution)
			assert.Empty(t, fx.HoldAsk)
			assert.Empty(t, c.St.PendingAsks())
		})
	}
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

func Permission(
	choice modelchoice.Prompt,
) canonical.Event {
	return canonical.Event{Kind: canonical.HookPermission, Choice: &choice}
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
	spawn.Tool.Kind, spawn.Tool.SpawnsScope = ledgertool.KindSubagent, "child"
	c.Mapped(spawn, HooksSource())
	require.True(t, c.St.ScopeOpen("child"))
	return c, turnID
}

func NestedSource() ingest.Source {
	s := HooksSource()
	s.Scope = "child"
	return s
}
