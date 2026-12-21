package event_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ARepeatedToolPhaseWritesNoRow(
	t *testing.T,
) {
	for _, channel := range []model.Channel{model.ChannelHooks, model.ChannelAPI} {
		t.Run(string(channel), func(
			t *testing.T,
		) {
			c := mapfix.LiveChatRows(t)
			c.Typed("go")
			s := mapfix.HooksSource()
			s.Channel = channel

			first, _ := c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"), s)
			again, _ := c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"), s)

			assert.Len(t, first, 1)
			assert.Empty(t, again, "a relay's retry records its fact once")
		})
	}
}

func TestMap_AToolCallRecordsWhatItsPhasesSay(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	pre := mapfix.ToolEvent(canonical.HookToolPre, "t1", "Edit")
	pre.Tool.Kind, pre.Tool.Target = "edit", "a.go"
	pre.Tool.Locations = []modeltool.Location{{Path: "a.go", Line: 2}}
	pre.Tool.EditBefore, pre.Tool.EditAfter = "a\n", "b\n"

	rows, _ := c.Mapped(pre, mapfix.HooksSource())
	body := mapfix.BodyOf[session.ToolCall](t, rows[0])
	assert.Equal(t, ledger.ToolPre, body.Phase)
	assert.Equal(t, []ledger.ToolLocation{{Path: "a.go", Line: 2}}, body.Locations)
	assert.NotEmpty(t, body.Diff, "an edit's change is shown from its start")

	post := canonical.Event{Kind: canonical.HookToolPost, Tool: &modeltool.Event{Name: "Edit"}}
	rows, _ = c.Mapped(post, mapfix.HooksSource())
	body = mapfix.BodyOf[session.ToolCall](t, rows[0])
	assert.Equal(t, "t1", body.ToolID, "an id-less end closes the open call of its name")
	assert.Equal(t, domaintool.StatusOK, body.Status)
}

func TestMap_AFailedToolSaysWhy(
	t *testing.T,
) {
	for status, want := range map[string]string{"": domaintool.StatusError, domaintool.StatusDeclined: domaintool.StatusDeclined} {
		c := mapfix.LiveChatRows(t)
		c.Typed("go")
		ev := mapfix.ToolEvent(canonical.HookToolFail, "t1", "Bash")
		ev.Tool.Status, ev.Tool.Error = status, "no"

		rows, _ := c.Mapped(ev, mapfix.HooksSource())

		body := mapfix.BodyOf[session.ToolCall](t, rows[0])
		assert.Equal(t, want, body.Status)
		assert.Equal(t, "no", body.Error)
	}
}

func TestMap_AnIDLessToolStartGetsAnIDOfItsOwn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "", "Bash"), mapfix.HooksSource())
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPre}, mapfix.HooksSource())

	assert.Contains(t, mapfix.BodyOf[session.ToolCall](t, rows[0]).ToolID, "tool-")
	assert.Empty(t, none)
}

func TestMap_SubagentToolCallsAreRecordedUnderTheirScope(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	ev := mapfix.ToolEvent(canonical.HookToolPre, "t1", "Read")
	ev.Subagent = &subagent.Event{ID: "A"}

	rows, _ := c.Mapped(ev, mapfix.HooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, "A", rows[0].Scope)
}

func TestMap_AToolRowCarriesItsTitleInputExitCodeAndInterrupt(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	pre := mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash")
	pre.Tool.Kind, pre.Tool.Title, pre.Tool.Input = "execute", "List the files", []byte(`{"command":"ls"}`)
	post := mapfix.ToolEvent(canonical.HookToolPost, "t1", "Bash")
	post.Tool.ExitCode, post.Tool.Input = new(0), pre.Tool.Input
	stopped := mapfix.ToolEvent(canonical.HookToolFail, "t2", "Bash")
	stopped.Tool.ExitCode, stopped.Tool.Interrupted = new(130), true

	rows, _ := c.Mapped(pre, mapfix.HooksSource())
	started := mapfix.BodyOf[session.ToolCall](t, rows[0])
	rows, _ = c.Mapped(post, mapfix.HooksSource())
	ran := mapfix.BodyOf[session.ToolCall](t, rows[0])
	rows, _ = c.Mapped(stopped, mapfix.HooksSource())
	failed := mapfix.BodyOf[session.ToolCall](t, rows[0])

	assert.Equal(t, "List the files", started.Title)
	assert.Equal(t, ledger.InputKey([]byte(`{"command":"ls"}`)), started.InputKey)
	assert.Empty(t, ran.InputKey, "a call is keyed once, by its first phase")
	assert.Nil(t, started.ExitCode, "a call still running has no exit code")
	require.NotNil(t, ran.ExitCode)
	assert.Equal(t, 0, *ran.ExitCode, "a zero exit is an answer")
	assert.False(t, ran.Interrupted)
	require.NotNil(t, failed.ExitCode)
	assert.Equal(t, 130, *failed.ExitCode)
	assert.True(t, failed.Interrupted)
}

func TestMap_AFinishedCallCarriesItsOutputOnlyWhenItIsShort(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	short := mapfix.ToolEvent(canonical.HookToolPost, "t1", "Bash")
	short.Tool.Output = "one\ntwo\n"
	long := mapfix.ToolEvent(canonical.HookToolPost, "t2", "Bash")
	long.Tool.Output = strings.Repeat("line\n", 6)

	rows, _ := c.Mapped(short, mapfix.HooksSource())
	assert.Equal(t, "one\ntwo", mapfix.BodyOf[session.ToolCall](t, rows[0]).Output)
	rows, _ = c.Mapped(long, mapfix.HooksSource())
	assert.Empty(t, mapfix.BodyOf[session.ToolCall](t, rows[0]).Output, "a long output stays in its blob")
}

func TestMap_OnlyACallIntoAnMCPServerNamesOne(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		kind, server, tool  string
		wantServer, wantMCP string
	}{
		"with its server":           {ledger.ToolKindMCP, "echo", "shout", "echo", "shout"},
		"on a channel naming none":  {ledger.ToolKindMCP, "", "shout", "", "shout"},
		"another kind naming tools": {"subagent", "", "spawnAgent", "", ""},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := mapfix.LiveChatRows(t)
			c.Typed("go")
			ev := mapfix.ToolEvent(canonical.HookToolPre, "t1", "call")
			ev.Tool.Kind, ev.Tool.MCPServer, ev.Tool.MCPTool = tc.kind, tc.server, tc.tool

			rows, _ := c.Mapped(ev, mapfix.HooksSource())

			body := mapfix.BodyOf[session.ToolCall](t, rows[0])
			assert.Equal(t, tc.wantServer, body.MCPServer)
			assert.Equal(t, tc.wantMCP, body.MCPTool)
		})
	}
}

func TestMap_AToolsEndClosesTheAsksItRaised(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	c.Mapped(mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"), mapfix.HooksSource())
	c.Mapped(mapfix.Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), mapfix.HooksSource())

	rows, _ := c.Mapped(mapfix.ToolEvent(canonical.HookToolPost, "t1", "Bash"), mapfix.HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, modelledger.KindAskResolved}, mapfix.Kinds(rows))
	assert.Equal(t, prompt.ResolutionProceeded, mapfix.BodyOf[session.AskResolved](t, rows[1]).Resolution)
}
