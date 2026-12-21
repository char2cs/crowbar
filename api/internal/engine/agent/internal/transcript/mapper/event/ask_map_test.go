package event_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AnAskBindsToTheOpenToolOfItsScope(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"), mapfix.HooksSource())

	rows, _ := c.Mapped(mapfix.Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), mapfix.HooksSource())

	assert.Equal(t, "t1", mapfix.BodyOf[session.Ask](t, rows[0]).ToolID)
}

func TestMap_AnAskSaysWhichOptionCarriesAReason(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(mapfix.Permission(modelchoice.Prompt{
		Kind: "tool_permission", ToolName: "Bash",
		Options: []modelchoice.Option{{ID: "allow", Kind: "allow"}, {ID: "deny", Kind: "deny", Reason: true}},
	}), mapfix.HooksSource())

	assert.JSONEq(t, `[{"id":"allow","kind":"allow"},{"id":"deny","kind":"deny","reason":true}]`,
		string(mapfix.BodyOf[session.Ask](t, rows[0]).Options))
}

func TestMap_AHeldAskIsAnswerable(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, fx := c.Mapped(mapfix.Permission(modelchoice.Prompt{
		Kind: "question", PromptID: "p1", Title: "Pick", Question: "which?", Mode: "form", Multi: true,
		Options:   []modelchoice.Option{{ID: "a", Kind: "answer", Label: "A"}},
		Questions: []modelchoice.Question{{ID: "q1", Text: "and?", Options: []modelchoice.Option{{ID: "b"}}}},
		Schema:    []byte(`{"type":"object"}`),
	}), mapfix.HooksSource())

	ask := mapfix.BodyOf[session.Ask](t, rows[0])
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
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	s := mapfix.HooksSource()
	s.Answerable = false

	rows, fx := c.Mapped(mapfix.Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), s)

	assert.False(t, mapfix.BodyOf[session.Ask](t, rows[0]).Answerable)
	assert.Empty(t, fx.HoldAsk)
	assert.Len(t, c.St.PendingAsks(), 1, "it is still asked, of the CLI's own surface")
}

func TestMap_AnAskIsOpenAndAnswerableExactlyWhenItIsHeld(
	t *testing.T,
) {
	ask := mapfix.Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"})
	inA := func(
		ev canonical.Event,
	) canonical.Event {
		ev.Subagent = &subagent.Event{ID: "A"}
		return ev
	}
	outlived := func(
		t *testing.T,
	) *mapfix.ChatRows {
		t.Helper()
		c := mapfix.LiveChatRows(t)
		c.Typed("go")
		c.Mapped(inA(canonical.Event{Kind: canonical.HookSubagentPre}), mapfix.HooksSource())
		c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"}, mapfix.HooksSource())
		return c
	}
	gone := mapfix.HooksSource()
	gone.RunnerID = "run-gone"
	unheld := mapfix.HooksSource()
	unheld.Answerable = false
	for name, tc := range map[string]struct {
		chat func(*testing.T) *mapfix.ChatRows
		Ev   canonical.Event
		src  ingest.Source
		held bool
	}{
		"held outside a turn":         {chat: mapfix.LiveChatRows, Ev: ask, src: mapfix.HooksSource(), held: true},
		"held in an outlived scope":   {chat: outlived, Ev: inA(ask), src: mapfix.HooksSource(), held: true},
		"of a runner past its exit":   {chat: mapfix.LiveChatRows, Ev: ask, src: gone},
		"unheld outside a turn":       {chat: mapfix.LiveChatRows, Ev: ask, src: unheld},
		"unheld in an outlived scope": {chat: outlived, Ev: inA(ask), src: unheld},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := tc.chat(t)

			rows, fx := c.Mapped(tc.Ev, tc.src)

			a := mapfix.BodyOf[session.Ask](t, rows[0])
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
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"), mapfix.HooksSource())
	s := mapfix.HooksSource()
	s.Channel = channel

	_, first := c.Mapped(mapfix.Permission(choice), s)
	rows, again := c.Mapped(mapfix.Permission(choice), s)

	assert.Empty(t, rows)
	assert.Equal(t, first.HoldAsk, again.HoldAsk, "the retry is held on the ask it repeats")
	assert.Len(t, c.St.PendingAsks(), 1)
}

func TestMap_ARepeatOfAnAskNotHeldIsNotHeld(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	s := mapfix.HooksSource()
	s.Answerable = false
	c.Mapped(mapfix.Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), s)

	_, fx := c.Mapped(mapfix.Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), mapfix.HooksSource())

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
			c := mapfix.LiveChatRows(t)
			c.Typed("go")
			openBashCall(c, "t1", `{"command":"ls","timeout":5}`)
			openBashCall(c, "t2", `{"command":"pwd"}`)

			rows, _ := c.Mapped(mapfix.Permission(modelchoice.Prompt{
				Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(tc.input),
			}), mapfix.HooksSource())

			assert.Equal(t, tc.want, mapfix.BodyOf[session.Ask](t, rows[0]).ToolID)
		})
	}
}

func openBashCall(
	c *mapfix.ChatRows,
	id string,
	input string,
) {
	ev := mapfix.ToolEvent(canonical.HookToolPre, id, "Bash")
	ev.Tool.Input = []byte(input)
	c.Mapped(ev, mapfix.HooksSource())
}

func TestRegression_AsksOfDifferentInputsNeverJoin(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"), mapfix.HooksSource())
	c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "t2", "Bash"), mapfix.HooksSource())
	ask := func(
		command string,
	) canonical.Event {
		return mapfix.Permission(modelchoice.Prompt{
			Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{"command":"` + command + `"}`),
		})
	}

	_, a := c.Mapped(ask("a"), mapfix.HooksSource())
	rows, b := c.Mapped(ask("b"), mapfix.HooksSource())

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
			c := mapfix.LiveChatRows(t)
			c.Typed("go")
			pre := mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash")
			pre.Tool.Input = []byte(`{"command":"ls"}`)
			c.Mapped(pre, mapfix.HooksSource())

			rows, fx := c.Mapped(mapfix.Permission(modelchoice.Prompt{
				Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(tc.input),
			}), mapfix.HooksSource())

			a := mapfix.BodyOf[session.Ask](t, rows[0])
			assert.Equal(t, tc.reports, fx.Unbound == a.AskID)
			assert.Equal(t, tc.reports, a.ToolID == "")
		})
	}
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	_, fx := c.Mapped(mapfix.Permission(modelchoice.Prompt{
		Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{"command":"ls"}`),
	}), mapfix.HooksSource())
	assert.Empty(t, fx.Unbound, "no call of its tool is open")
}

func TestMap_AnAPIAskCrowbarDoesNotHoldIsClosedAsRefused(
	t *testing.T,
) {
	api := func(
		edit func(*ingest.Source),
	) ingest.Source {
		s := mapfix.HooksSource()
		s.Channel = model.ChannelAPI
		edit(&s)
		return s
	}
	bash := mapfix.Permission(modelchoice.Prompt{Kind: "tool_permission", ToolName: "Bash"})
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
			c := mapfix.LiveChatRows(t)
			c.Typed("go")

			rows, fx := c.Mapped(tc.Ev, tc.src)

			require.Equal(t, []modelledger.Kind{modelledger.KindAsk, modelledger.KindAskResolved}, mapfix.Kinds(rows))
			assert.Equal(t, ledger.ResolutionRefused, mapfix.BodyOf[session.AskResolved](t, rows[1]).Resolution)
			assert.Empty(t, fx.HoldAsk)
			assert.Empty(t, c.St.PendingAsks())
		})
	}
}
