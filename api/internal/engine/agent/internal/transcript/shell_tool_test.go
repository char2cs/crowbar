package transcript_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestMap_ABackgroundedCommandStartsAShellOnce(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("serve it")

	rows, _ := c.mapped(backgroundCall("call-1", "sh-1"), hooksSource())

	require.Equal(t, []ledger.Kind{ledger.KindToolCall, ledger.KindShell}, kinds(rows))
	assert.Equal(t, turnID, rows[1].TurnID)
	assert.Equal(t, []ledger.ShellBody{{Phase: ledger.ShellStart, ShellID: "sh-1", Kind: ledger.ShellKindShell, Command: "npm run dev", Label: "Dev server"}},
		shellRowsOf(t, rows))
	again, _ := c.mapped(backgroundCall("call-1", "sh-1"), hooksSource())
	assert.Empty(t, again)
	shell, ok := c.st.ShellOf("sh-1")
	require.True(t, ok)
	assert.True(t, shell.Live())
}

func TestMap_ACallThatIsNoCommandStartsNoShell(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("plan")
	ev := backgroundCall("call-1", "7")
	ev.Tool.Kind = "plan"

	rows, _ := c.mapped(ev, hooksSource())

	assert.Equal(t, []ledger.Kind{ledger.KindToolCall}, kinds(rows))
}

func TestMap_ASubagentsBackgroundCommandRunsAsItsOwn(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("delegate")

	rows, _ := c.mapped(delegatedCall("call-1", "sh-1"), hooksSource())

	require.Len(t, shellRowsOf(t, rows), 1)
	shell, ok := c.st.ShellOf("sh-1")
	require.True(t, ok)
	assert.Equal(t, "A", shell.Scope)
	assert.True(t, shell.Live())
}

func TestMap_AMonitorIsAShellOfItsOwnKind(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("watch the log")
	ev := backgroundCall("call-1", "mon-1")
	ev.Tool.Target, ev.Tool.Title, ev.Tool.Cwd = "tail -f app.log", "Watch the log", "/work"
	ev.Tool.ShellKind, ev.Tool.ShellPersistent, ev.Tool.ShellTimeoutMS = "monitor", true, 300000

	rows, _ := c.mapped(ev, hooksSource())

	assert.Equal(t, []ledger.ShellBody{{
		Phase: ledger.ShellStart, ShellID: "mon-1", Kind: ledger.ShellKindMonitor, Command: "tail -f app.log",
		Label: "Watch the log", Cwd: "/work", Persistent: true, TimeoutMS: 300000,
	}}, shellRowsOf(t, rows))
}

func TestMap_ACommandBecomesAShellOnlyOnceItsProcessGetsInputAndEndsWithItsCall(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("serve it")
	rows, _ := c.mapped(commandPre(), hooksSource())
	c.commit(rows...)
	assert.Empty(t, shellRowsOf(t, rows), "a started command is no shell")

	rows, _ = c.mapped(terminalInput("item-1", "10527"), hooksSource())
	require.Equal(t, []ledger.Kind{ledger.KindShell}, kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, []ledger.ShellBody{{
		Phase: ledger.ShellStart, ShellID: "item-1", Kind: ledger.ShellKindShell, Command: "npm run dev", Cwd: "/work", Ref: "10527",
	}}, shellRowsOf(t, rows))
	c.commit(rows...)
	rows, _ = c.mapped(terminalInput("item-1", "10527"), hooksSource())
	assert.Empty(t, rows, "a second poll starts nothing")

	post := toolEvent(model.HookToolPost, "item-1", "commandExecution")
	post.Tool.Kind, post.Tool.Output = "execute", strings.Repeat("x", 3000)+"\nlast line\n"
	code := 2
	post.Tool.ExitCode = &code
	rows, _ = c.mapped(post, hooksSource())
	ends := shellRowsOf(t, rows)
	require.Len(t, ends, 1)
	assert.Equal(t, ledger.ShellBody{
		Phase: ledger.ShellEnd, ShellID: "item-1", Status: ledger.ShellFailed, ExitCode: &code, Tail: ends[0].Tail,
	}, ends[0])
	assert.LessOrEqual(t, len(ends[0].Tail), ledger.ShellTailBytes)
	assert.True(t, strings.HasSuffix(ends[0].Tail, "last line"))
}

func TestMap_InputToACommandThatIsNotOpenStartsNoShell(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("run")

	rows, _ := c.mapped(terminalInput("nothing", "9"), hooksSource())
	assert.Empty(t, rows, "no such command")

	pre := commandPre()
	rows, _ = c.mapped(pre, hooksSource())
	c.commit(rows...)
	post := toolEvent(model.HookToolPost, "item-1", "commandExecution")
	post.Tool.Kind = "execute"
	rows, _ = c.mapped(post, hooksSource())
	c.commit(rows...)
	rows, _ = c.mapped(terminalInput("item-1", "10527"), hooksSource())
	assert.Empty(t, rows, "a command that ended is no shell")
}

func TestMap_InputThatNamesOnlyTheProcessFindsItsOpenCommand(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("serve it")
	rows, _ := c.mapped(commandPre(), hooksSource())
	c.commit(rows...)

	rows, _ = c.mapped(terminalInput("write-stdin-call", "10527"), hooksSource())

	assert.Equal(t, "item-1", shellRowsOf(t, rows)[0].ShellID)
}

func TestMap_ACallInterruptedEndsItsShellStopped(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("serve it")
	rows, _ := c.mapped(commandPre(), hooksSource())
	c.commit(rows...)
	rows, _ = c.mapped(terminalInput("item-1", "10527"), hooksSource())
	c.commit(rows...)

	fail := toolEvent(model.HookToolFail, "item-1", "commandExecution")
	fail.Tool.Kind, fail.Tool.Interrupted = "execute", true
	rows, _ = c.mapped(fail, hooksSource())

	assert.Equal(t, ledger.ShellStopped, shellRowsOf(t, rows)[0].Status)
}
