package transcript_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func TestMap_ARepeatedToolPhaseWritesNoRow(
	t *testing.T,
) {
	for _, channel := range []session.Channel{session.ChannelHooks, session.ChannelAPI} {
		t.Run(string(channel), func(
			t *testing.T,
		) {
			c := liveChatRows(t)
			c.typed("go")
			s := hooksSource()
			s.Channel = channel

			first, _ := c.mapped(toolEvent(hook.ToolPre, "t1", "Bash"), s)
			again, _ := c.mapped(toolEvent(hook.ToolPre, "t1", "Bash"), s)

			assert.Len(t, first, 1)
			assert.Empty(t, again, "a relay's retry records its fact once")
		})
	}
}

func TestMap_AToolCallRecordsWhatItsPhasesSay(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	pre := toolEvent(hook.ToolPre, "t1", "Edit")
	pre.Tool.Kind, pre.Tool.Target = "edit", "a.go"
	pre.Tool.Locations = []modeltool.Location{{Path: "a.go", Line: 2}}
	pre.Tool.EditBefore, pre.Tool.EditAfter = "a\n", "b\n"

	rows, _ := c.mapped(pre, hooksSource())
	body := bodyOf[ledger.ToolCall](t, rows[0])
	assert.Equal(t, ledger.ToolPre, body.Phase)
	assert.Equal(t, []ledger.ToolLocation{{Path: "a.go", Line: 2}}, body.Locations)
	assert.NotEmpty(t, body.Diff, "an edit's change is shown from its start")

	post := canonical.Event{Kind: hook.ToolPost, Tool: &modeltool.Event{Name: "Edit"}}
	rows, _ = c.mapped(post, hooksSource())
	body = bodyOf[ledger.ToolCall](t, rows[0])
	assert.Equal(t, "t1", body.ToolID, "an id-less end closes the open call of its name")
	assert.Equal(t, domain.ToolStatusOK, body.Status)
}

func TestMap_AFailedToolSaysWhy(
	t *testing.T,
) {
	for status, want := range map[string]string{"": domain.ToolStatusError, domain.ToolStatusDeclined: domain.ToolStatusDeclined} {
		c := liveChatRows(t)
		c.typed("go")
		ev := toolEvent(hook.ToolFail, "t1", "Bash")
		ev.Tool.Status, ev.Tool.Error = status, "no"

		rows, _ := c.mapped(ev, hooksSource())

		body := bodyOf[ledger.ToolCall](t, rows[0])
		assert.Equal(t, want, body.Status)
		assert.Equal(t, "no", body.Error)
	}
}

func TestMap_AnIDLessToolStartGetsAnIDOfItsOwn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")

	rows, _ := c.mapped(toolEvent(hook.ToolPre, "", "Bash"), hooksSource())
	none, _ := c.mapped(canonical.Event{Kind: hook.ToolPre}, hooksSource())

	assert.Contains(t, bodyOf[ledger.ToolCall](t, rows[0]).ToolID, "tool-")
	assert.Empty(t, none)
}

func TestMap_SubagentToolCallsAreRecordedUnderTheirScope(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	ev := toolEvent(hook.ToolPre, "t1", "Read")
	ev.Subagent = &subagent.Event{ID: "A"}

	rows, _ := c.mapped(ev, hooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, "A", rows[0].Scope)
}

func TestMap_AToolRowCarriesItsTitleInputExitCodeAndInterrupt(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	pre := toolEvent(hook.ToolPre, "t1", "Bash")
	pre.Tool.Kind, pre.Tool.Title, pre.Tool.Input = "execute", "List the files", []byte(`{"command":"ls"}`)
	post := toolEvent(hook.ToolPost, "t1", "Bash")
	post.Tool.ExitCode, post.Tool.Input = new(0), pre.Tool.Input
	stopped := toolEvent(hook.ToolFail, "t2", "Bash")
	stopped.Tool.ExitCode, stopped.Tool.Interrupted = new(130), true

	rows, _ := c.mapped(pre, hooksSource())
	started := bodyOf[ledger.ToolCall](t, rows[0])
	rows, _ = c.mapped(post, hooksSource())
	ran := bodyOf[ledger.ToolCall](t, rows[0])
	rows, _ = c.mapped(stopped, hooksSource())
	failed := bodyOf[ledger.ToolCall](t, rows[0])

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
	c := liveChatRows(t)
	c.typed("go")
	short := toolEvent(hook.ToolPost, "t1", "Bash")
	short.Tool.Output = "one\ntwo\n"
	long := toolEvent(hook.ToolPost, "t2", "Bash")
	long.Tool.Output = strings.Repeat("line\n", 6)

	rows, _ := c.mapped(short, hooksSource())
	assert.Equal(t, "one\ntwo", bodyOf[ledger.ToolCall](t, rows[0]).Output)
	rows, _ = c.mapped(long, hooksSource())
	assert.Empty(t, bodyOf[ledger.ToolCall](t, rows[0]).Output, "a long output stays in its blob")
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
			c := liveChatRows(t)
			c.typed("go")
			ev := toolEvent(hook.ToolPre, "t1", "call")
			ev.Tool.Kind, ev.Tool.MCPServer, ev.Tool.MCPTool = tc.kind, tc.server, tc.tool

			rows, _ := c.mapped(ev, hooksSource())

			body := bodyOf[ledger.ToolCall](t, rows[0])
			assert.Equal(t, tc.wantServer, body.MCPServer)
			assert.Equal(t, tc.wantMCP, body.MCPTool)
		})
	}
}

func TestMap_AToolsEndClosesTheAsksItRaised(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	c.mapped(toolEvent(hook.ToolPre, "t1", "Bash"), hooksSource())
	c.mapped(permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), hooksSource())

	rows, _ := c.mapped(toolEvent(hook.ToolPost, "t1", "Bash"), hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindAskResolved}, kinds(rows))
	assert.Equal(t, ledger.ResolutionProceeded, bodyOf[ledger.AskResolved](t, rows[1]).Resolution)
}
