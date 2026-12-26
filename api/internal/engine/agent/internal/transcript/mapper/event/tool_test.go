package event_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestMap_ARepeatedToolPhaseWritesNoRow(
	t *testing.T,
) {
	for _, channel := range []model.Channel{model.ChannelHooks, model.ChannelAPI} {
		t.Run(string(channel), func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Typed("go")
			s := HooksSource()
			s.Channel = channel

			first, _ := c.Mapped(ToolEvent(canonical.HookToolPre, "t1", "Bash"), s)
			again, _ := c.Mapped(ToolEvent(canonical.HookToolPre, "t1", "Bash"), s)

			assert.Len(t, first, 1)
			assert.Empty(t, again, "a relay's retry records its fact once")
		})
	}
}

func TestMap_AToolCallRecordsWhatItsPhasesSay(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	pre := ToolEvent(canonical.HookToolPre, "t1", "Edit")
	pre.Tool.Kind, pre.Tool.Target = "edit", "a.go"
	pre.Tool.Locations = []modeltool.Location{{Path: "a.go", Line: 2}}
	pre.Tool.EditBefore, pre.Tool.EditAfter = "a\n", "b\n"

	rows, _ := c.Mapped(pre, HooksSource())
	body := BodyOf[session.ToolCall](t, rows[0])
	assert.Equal(t, ledgertool.Pre, body.Phase)
	assert.Equal(t, []ledgertool.Location{{Path: "a.go", Line: 2}}, body.Locations)
	assert.NotEmpty(t, body.Diff, "an edit's change is shown from its start")

	post := canonical.Event{Kind: canonical.HookToolPost, Tool: &modeltool.Event{Name: "Edit"}}
	rows, _ = c.Mapped(post, HooksSource())
	body = BodyOf[session.ToolCall](t, rows[0])
	assert.Equal(t, "t1", body.ToolID, "an id-less end closes the open call of its name")
	assert.Equal(t, domaintool.StatusOK, body.Status)
}

func TestMap_AFailedToolSaysWhy(
	t *testing.T,
) {
	for status, want := range map[string]string{"": domaintool.StatusError, domaintool.StatusDeclined: domaintool.StatusDeclined} {
		c := LiveChatRows(t)
		c.Typed("go")
		ev := ToolEvent(canonical.HookToolFail, "t1", "Bash")
		ev.Tool.Status, ev.Tool.Error = status, "no"

		rows, _ := c.Mapped(ev, HooksSource())

		body := BodyOf[session.ToolCall](t, rows[0])
		assert.Equal(t, want, body.Status)
		assert.Equal(t, "no", body.Error)
	}
}

func TestMap_AnIDLessToolStartGetsAnIDOfItsOwn(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(ToolEvent(canonical.HookToolPre, "", "Bash"), HooksSource())
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPre}, HooksSource())

	assert.Contains(t, BodyOf[session.ToolCall](t, rows[0]).ToolID, "tool-")
	assert.Empty(t, none)
}

func TestMap_SubagentToolCallsAreRecordedUnderTheirScope(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	ev := ToolEvent(canonical.HookToolPre, "t1", "Read")
	ev.Subagent = &subagent.Event{ID: "A"}

	rows, _ := c.Mapped(ev, HooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, "A", rows[0].Scope)
}

func TestMap_AToolRowCarriesItsTitleInputExitCodeAndInterrupt(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	pre := ToolEvent(canonical.HookToolPre, "t1", "Bash")
	pre.Tool.Kind, pre.Tool.Title, pre.Tool.Input = "execute", "List the files", []byte(`{"command":"ls"}`)
	post := ToolEvent(canonical.HookToolPost, "t1", "Bash")
	post.Tool.ExitCode, post.Tool.Input = new(0), pre.Tool.Input
	stopped := ToolEvent(canonical.HookToolFail, "t2", "Bash")
	stopped.Tool.ExitCode, stopped.Tool.Interrupted = new(130), true

	rows, _ := c.Mapped(pre, HooksSource())
	started := BodyOf[session.ToolCall](t, rows[0])
	rows, _ = c.Mapped(post, HooksSource())
	ran := BodyOf[session.ToolCall](t, rows[0])
	rows, _ = c.Mapped(stopped, HooksSource())
	failed := BodyOf[session.ToolCall](t, rows[0])

	assert.Equal(t, "List the files", started.Title)
	assert.Equal(t, ledgertool.InputKey([]byte(`{"command":"ls"}`)), started.InputKey)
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
	c := LiveChatRows(t)
	c.Typed("go")
	short := ToolEvent(canonical.HookToolPost, "t1", "Bash")
	short.Tool.Output = "one\ntwo\n"
	long := ToolEvent(canonical.HookToolPost, "t2", "Bash")
	long.Tool.Output = strings.Repeat("line\n", 6)

	rows, _ := c.Mapped(short, HooksSource())
	assert.Equal(t, "one\ntwo", BodyOf[session.ToolCall](t, rows[0]).Output)
	rows, _ = c.Mapped(long, HooksSource())
	assert.Empty(t, BodyOf[session.ToolCall](t, rows[0]).Output, "a long output stays in its blob")
}

func TestMap_OnlyACallIntoAnMCPServerNamesOne(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		kind, server, tool  string
		wantServer, wantMCP string
	}{
		"with its server":           {ledgertool.KindMCP, "echo", "shout", "echo", "shout"},
		"on a channel naming none":  {ledgertool.KindMCP, "", "shout", "", "shout"},
		"another kind naming tools": {"subagent", "", "spawnAgent", "", ""},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Typed("go")
			ev := ToolEvent(canonical.HookToolPre, "t1", "call")
			ev.Tool.Kind, ev.Tool.MCPServer, ev.Tool.MCPTool = tc.kind, tc.server, tc.tool

			rows, _ := c.Mapped(ev, HooksSource())

			body := BodyOf[session.ToolCall](t, rows[0])
			assert.Equal(t, tc.wantServer, body.MCPServer)
			assert.Equal(t, tc.wantMCP, body.MCPTool)
		})
	}
}

func TestMap_AToolsEndClosesTheAsksItRaised(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	c.Mapped(ToolEvent(canonical.HookToolPre, "t1", "Bash"), HooksSource())
	c.Mapped(Permission(choice.Prompt{Kind: "tool_permission", ToolName: "Bash"}), HooksSource())

	rows, _ := c.Mapped(ToolEvent(canonical.HookToolPost, "t1", "Bash"), HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, modelledger.KindAskResolved}, Kinds(rows))
	assert.Equal(t, prompt.ResolutionProceeded, BodyOf[session.AskResolved](t, rows[1]).Resolution)
}
