package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestMap_AnAskBindsToTheOpenToolOfItsScope(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	c.mapped(toolEvent(model.HookToolPre, "t1", "Bash"), hooksSource())

	rows, _ := c.mapped(permission(model.ChoicePrompt{Kind: "tool_permission", ToolName: "Bash"}), hooksSource())

	assert.Equal(t, "t1", bodyOf[ledger.Ask](t, rows[0]).ToolID)
}

func TestMap_AnAskSaysWhichOptionCarriesAReason(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")

	rows, _ := c.mapped(permission(model.ChoicePrompt{
		Kind: "tool_permission", ToolName: "Bash",
		Options: []model.ChoiceOption{{ID: "allow", Kind: "allow"}, {ID: "deny", Kind: "deny", Reason: true}},
	}), hooksSource())

	assert.JSONEq(t, `[{"id":"allow","kind":"allow"},{"id":"deny","kind":"deny","reason":true}]`,
		string(bodyOf[ledger.Ask](t, rows[0]).Options))
}

func TestMap_AHeldAskIsAnswerable(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")

	rows, fx := c.mapped(permission(model.ChoicePrompt{
		Kind: "question", PromptID: "p1", Title: "Pick", Question: "which?", Mode: "form", Multi: true,
		Options:   []model.ChoiceOption{{ID: "a", Kind: "answer", Label: "A"}},
		Questions: []model.PromptQuestion{{ID: "q1", Text: "and?", Options: []model.ChoiceOption{{ID: "b"}}}},
		Schema:    []byte(`{"type":"object"}`),
	}), hooksSource())

	ask := bodyOf[ledger.Ask](t, rows[0])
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
	c := liveChatRows(t)
	c.typed("go")
	s := hooksSource()
	s.Answerable = false

	rows, fx := c.mapped(permission(model.ChoicePrompt{Kind: "tool_permission", ToolName: "Bash"}), s)

	assert.False(t, bodyOf[ledger.Ask](t, rows[0]).Answerable)
	assert.Empty(t, fx.HoldAsk)
	assert.Len(t, c.st.PendingAsks(), 1, "it is still asked, of the CLI's own surface")
}

func TestMap_AnAskIsOpenAndAnswerableExactlyWhenItIsHeld(
	t *testing.T,
) {
	ask := permission(model.ChoicePrompt{Kind: "tool_permission", ToolName: "Bash"})
	inA := func(
		ev model.CanonicalEvent,
	) model.CanonicalEvent {
		ev.Subagent = &model.SubagentEvent{ID: "A"}
		return ev
	}
	outlived := func(
		t *testing.T,
	) *chatRows {
		t.Helper()
		c := liveChatRows(t)
		c.typed("go")
		c.mapped(inA(model.CanonicalEvent{Kind: model.HookSubagentPre}), hooksSource())
		c.mapped(model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"}, hooksSource())
		return c
	}
	gone := hooksSource()
	gone.RunnerID = "run-gone"
	unheld := hooksSource()
	unheld.Answerable = false
	for name, tc := range map[string]struct {
		chat func(*testing.T) *chatRows
		ev   model.CanonicalEvent
		src  transcript.RowSource
		held bool
	}{
		"held outside a turn":         {chat: liveChatRows, ev: ask, src: hooksSource(), held: true},
		"held in an outlived scope":   {chat: outlived, ev: inA(ask), src: hooksSource(), held: true},
		"of a runner past its exit":   {chat: liveChatRows, ev: ask, src: gone},
		"unheld outside a turn":       {chat: liveChatRows, ev: ask, src: unheld},
		"unheld in an outlived scope": {chat: outlived, ev: inA(ask), src: unheld},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := tc.chat(t)

			rows, fx := c.mapped(tc.ev, tc.src)

			a := bodyOf[ledger.Ask](t, rows[0])
			assert.Equal(t, tc.held, a.Answerable)
			assert.Equal(t, tc.held, fx.HoldAsk == a.AskID)
			assert.Equal(t, tc.held, len(c.st.PendingAsks()) == 1, "held, it stays open; unheld, nothing waits on it")
		})
	}
}

func TestMap_ARepeatedAskJoinsTheFirst(
	t *testing.T,
) {
	for name, choice := range map[string]model.ChoicePrompt{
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
	choice model.ChoicePrompt,
	channel model.Channel,
) {
	t.Helper()
	c := liveChatRows(t)
	c.typed("go")
	c.mapped(toolEvent(model.HookToolPre, "t1", "Bash"), hooksSource())
	s := hooksSource()
	s.Channel = channel

	_, first := c.mapped(permission(choice), s)
	rows, again := c.mapped(permission(choice), s)

	assert.Empty(t, rows)
	assert.Equal(t, first.HoldAsk, again.HoldAsk, "the retry is held on the ask it repeats")
	assert.Len(t, c.st.PendingAsks(), 1)
}

func TestMap_ARepeatOfAnAskNotHeldIsNotHeld(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	s := hooksSource()
	s.Answerable = false
	c.mapped(permission(model.ChoicePrompt{Kind: "tool_permission", ToolName: "Bash"}), s)

	_, fx := c.mapped(permission(model.ChoicePrompt{Kind: "tool_permission", ToolName: "Bash"}), hooksSource())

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
			c := liveChatRows(t)
			c.typed("go")
			openBashCall(c, "t1", `{"command":"ls","timeout":5}`)
			openBashCall(c, "t2", `{"command":"pwd"}`)

			rows, _ := c.mapped(permission(model.ChoicePrompt{
				Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(tc.input),
			}), hooksSource())

			assert.Equal(t, tc.want, bodyOf[ledger.Ask](t, rows[0]).ToolID)
		})
	}
}

func openBashCall(
	c *chatRows,
	id string,
	input string,
) {
	ev := toolEvent(model.HookToolPre, id, "Bash")
	ev.Tool.Input = []byte(input)
	c.mapped(ev, hooksSource())
}

func TestRegression_AsksOfDifferentInputsNeverJoin(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	c.mapped(toolEvent(model.HookToolPre, "t1", "Bash"), hooksSource())
	c.mapped(toolEvent(model.HookToolPre, "t2", "Bash"), hooksSource())
	ask := func(
		command string,
	) model.CanonicalEvent {
		return permission(model.ChoicePrompt{
			Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{"command":"` + command + `"}`),
		})
	}

	_, a := c.mapped(ask("a"), hooksSource())
	rows, b := c.mapped(ask("b"), hooksSource())

	require.Len(t, rows, 1, "b is an ask of its own")
	assert.NotEmpty(t, b.HoldAsk)
	assert.NotEqual(t, a.HoldAsk, b.HoldAsk, "each holds its own relay")
	assert.Len(t, c.st.PendingAsks(), 2)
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
			c := liveChatRows(t)
			c.typed("go")
			pre := toolEvent(model.HookToolPre, "t1", "Bash")
			pre.Tool.Input = []byte(`{"command":"ls"}`)
			c.mapped(pre, hooksSource())

			rows, fx := c.mapped(permission(model.ChoicePrompt{
				Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(tc.input),
			}), hooksSource())

			a := bodyOf[ledger.Ask](t, rows[0])
			assert.Equal(t, tc.reports, fx.Unbound == a.AskID)
			assert.Equal(t, tc.reports, a.ToolID == "")
		})
	}
	c := liveChatRows(t)
	c.typed("go")
	_, fx := c.mapped(permission(model.ChoicePrompt{
		Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{"command":"ls"}`),
	}), hooksSource())
	assert.Empty(t, fx.Unbound, "no call of its tool is open")
}

func TestMap_AnAPIAskCrowbarDoesNotHoldIsClosedAsRefused(
	t *testing.T,
) {
	api := func(
		edit func(*transcript.RowSource),
	) transcript.RowSource {
		s := hooksSource()
		s.Channel = model.ChannelAPI
		edit(&s)
		return s
	}
	bash := permission(model.ChoicePrompt{Kind: "tool_permission", ToolName: "Bash"})
	for name, tc := range map[string]struct {
		ev  model.CanonicalEvent
		src transcript.RowSource
	}{
		"one it cannot hold": {bash, api(func(
			s *transcript.RowSource,
		) {
			s.Answerable = false
		})},
		"one offering no choice": {model.CanonicalEvent{Kind: model.HookPermission}, api(func(
			*transcript.RowSource,
		) {
		})},
		"of a runner past its exit": {bash, api(func(
			s *transcript.RowSource,
		) {
			s.RunnerID = "run-gone"
		})},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := liveChatRows(t)
			c.typed("go")

			rows, fx := c.mapped(tc.ev, tc.src)

			require.Equal(t, []ledger.Kind{ledger.KindAsk, ledger.KindAskResolved}, kinds(rows))
			assert.Equal(t, ledger.ResolutionRefused, bodyOf[ledger.AskResolved](t, rows[1]).Resolution)
			assert.Empty(t, fx.HoldAsk)
			assert.Empty(t, c.st.PendingAsks())
		})
	}
}
