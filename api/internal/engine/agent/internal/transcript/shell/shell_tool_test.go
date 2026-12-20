package shell_test

import (
	"strings"
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ABackgroundedCommandStartsAShellOnce(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("serve it")

	rows, _ := c.Mapped(mapfix.BackgroundCall("call-1", "sh-1"), mapfix.HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, modelledger.KindShell}, mapfix.Kinds(rows))
	assert.Equal(t, turnID, rows[1].TurnID)
	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellStart, ShellID: "sh-1", Kind: ledger.ShellKindShell, Command: "npm run dev", Label: "Dev server"}},
		mapfix.ShellRowsOf(t, rows))
	again, _ := c.Mapped(mapfix.BackgroundCall("call-1", "sh-1"), mapfix.HooksSource())
	assert.Empty(t, again)
	shell, ok := c.St.ShellOf("sh-1")
	require.True(t, ok)
	assert.True(t, shell.Live())
}

func TestMap_ACallThatIsNoCommandStartsNoShell(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("plan")
	ev := mapfix.BackgroundCall("call-1", "7")
	ev.Tool.Kind = "plan"

	rows, _ := c.Mapped(ev, mapfix.HooksSource())

	assert.Equal(t, []modelledger.Kind{modelledger.KindToolCall}, mapfix.Kinds(rows))
}

func TestMap_ASubagentsBackgroundCommandRunsAsItsOwn(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("delegate")

	rows, _ := c.Mapped(mapfix.DelegatedCall("call-1", "sh-1"), mapfix.HooksSource())

	require.Len(t, mapfix.ShellRowsOf(t, rows), 1)
	shell, ok := c.St.ShellOf("sh-1")
	require.True(t, ok)
	assert.Equal(t, "A", shell.Scope)
	assert.True(t, shell.Live())
}

func TestMap_AMonitorIsAShellOfItsOwnKind(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("watch the log")
	ev := mapfix.BackgroundCall("call-1", "mon-1")
	ev.Tool.Target, ev.Tool.Title, ev.Tool.Cwd = "tail -f app.log", "Watch the log", "/work"
	ev.Tool.ShellKind, ev.Tool.ShellPersistent, ev.Tool.ShellTimeoutMS = "monitor", true, 300000

	rows, _ := c.Mapped(ev, mapfix.HooksSource())

	assert.Equal(t, []session.ShellBody{{
		Phase: ledger.ShellStart, ShellID: "mon-1", Kind: ledger.ShellKindMonitor, Command: "tail -f app.log",
		Label: "Watch the log", Cwd: "/work", Persistent: true, TimeoutMS: 300000,
	}}, mapfix.ShellRowsOf(t, rows))
}

func TestMap_ACommandBecomesAShellOnlyOnceItsProcessGetsInputAndEndsWithItsCall(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("serve it")
	rows, _ := c.Mapped(mapfix.CommandPre(), mapfix.HooksSource())
	c.Commit(rows...)
	assert.Empty(t, mapfix.ShellRowsOf(t, rows), "a started command is no shell")

	rows, _ = c.Mapped(mapfix.TerminalInput("item-1", "10527"), mapfix.HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindShell}, mapfix.Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, []session.ShellBody{{
		Phase: ledger.ShellStart, ShellID: "item-1", Kind: ledger.ShellKindShell, Command: "npm run dev", Cwd: "/work", Ref: "10527",
	}}, mapfix.ShellRowsOf(t, rows))
	c.Commit(rows...)
	rows, _ = c.Mapped(mapfix.TerminalInput("item-1", "10527"), mapfix.HooksSource())
	assert.Empty(t, rows, "a second poll starts nothing")

	post := mapfix.ToolEvent(canonical.HookToolPost, "item-1", "commandExecution")
	post.Tool.Kind, post.Tool.Output = "execute", strings.Repeat("x", 3000)+"\nlast line\n"
	code := 2
	post.Tool.ExitCode = &code
	rows, _ = c.Mapped(post, mapfix.HooksSource())
	ends := mapfix.ShellRowsOf(t, rows)
	require.Len(t, ends, 1)
	assert.Equal(t, session.ShellBody{
		Phase: ledger.ShellEnd, ShellID: "item-1", Status: ledger.ShellFailed, ExitCode: &code, Tail: ends[0].Tail,
	}, ends[0])
	assert.LessOrEqual(t, len(ends[0].Tail), ledger.ShellTailBytes)
	assert.True(t, strings.HasSuffix(ends[0].Tail, "last line"))
}

func TestMap_InputToACommandThatIsNotOpenStartsNoShell(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("run")

	rows, _ := c.Mapped(mapfix.TerminalInput("nothing", "9"), mapfix.HooksSource())
	assert.Empty(t, rows, "no such command")

	pre := mapfix.CommandPre()
	rows, _ = c.Mapped(pre, mapfix.HooksSource())
	c.Commit(rows...)
	post := mapfix.ToolEvent(canonical.HookToolPost, "item-1", "commandExecution")
	post.Tool.Kind = "execute"
	rows, _ = c.Mapped(post, mapfix.HooksSource())
	c.Commit(rows...)
	rows, _ = c.Mapped(mapfix.TerminalInput("item-1", "10527"), mapfix.HooksSource())
	assert.Empty(t, rows, "a command that ended is no shell")
}

func TestMap_InputThatNamesOnlyTheProcessFindsItsOpenCommand(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("serve it")
	rows, _ := c.Mapped(mapfix.CommandPre(), mapfix.HooksSource())
	c.Commit(rows...)

	rows, _ = c.Mapped(mapfix.TerminalInput("write-stdin-call", "10527"), mapfix.HooksSource())

	assert.Equal(t, "item-1", mapfix.ShellRowsOf(t, rows)[0].ShellID)
}

func TestMap_ACallInterruptedEndsItsShellStopped(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("serve it")
	rows, _ := c.Mapped(mapfix.CommandPre(), mapfix.HooksSource())
	c.Commit(rows...)
	rows, _ = c.Mapped(mapfix.TerminalInput("item-1", "10527"), mapfix.HooksSource())
	c.Commit(rows...)

	fail := mapfix.ToolEvent(canonical.HookToolFail, "item-1", "commandExecution")
	fail.Tool.Kind, fail.Tool.Interrupted = "execute", true
	rows, _ = c.Mapped(fail, mapfix.HooksSource())

	assert.Equal(t, ledger.ShellStopped, mapfix.ShellRowsOf(t, rows)[0].Status)
}
