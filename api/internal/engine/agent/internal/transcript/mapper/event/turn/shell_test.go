package turn_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestMap_AShellEndsByItsStopOrItsNotificationAndByNothingElse(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("serve it")
	c.Mapped(BackgroundCall("call-1", "sh-1"), HooksSource())
	c.Mapped(BackgroundCall("call-2", "sh-2"), HooksSource())

	stop := ToolEvent(canonical.HookToolPost, "call-3", "stop")
	stop.Tool.Kind, stop.Tool.StopsShell = "meta", "sh-1"
	rows, _ := c.Mapped(stop, HooksSource())
	assert.Equal(t, []session.ShellBody{{Phase: ledgershell.End, ShellID: "sh-1", Status: ledgershell.Stopped}},
		ShellRowsOf(t, rows))

	rows, _ = c.Mapped(ShellEnded("sh-2", "failed"), HooksSource())
	assert.Equal(t, []session.ShellBody{{Phase: ledgershell.End, ShellID: "sh-2", Status: ledgershell.Failed}},
		ShellRowsOf(t, rows))

	for _, ev := range []canonical.Event{ShellEnded("sh-1", "finished"), ShellEnded("sh-2", "finished"), ShellEnded("agent-9", "finished")} {
		rows, _ = c.Mapped(ev, HooksSource())
		assert.Empty(t, ShellRowsOf(t, rows), "an ended or unknown task ends nothing")
	}
}

func TestMap_AnUnknownEndStatusReadsFinished(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("serve it")
	c.Mapped(BackgroundCall("call-1", "sh-1"), HooksSource())

	rows, _ := c.Mapped(ShellEnded("sh-1", "gone"), HooksSource())

	assert.Equal(t, []session.ShellBody{{Phase: ledgershell.End, ShellID: "sh-1", Status: ledgershell.Finished}},
		ShellRowsOf(t, rows))
}

func TestMap_AReportOfWhatStillRunsEndsOnlyASubagentsMissingShell(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(BackgroundCall("call-1", "main"), HooksSource())
	c.Mapped(DelegatedCall("call-2", "kept"), HooksSource())
	c.Mapped(DelegatedCall("call-3", "gone"), HooksSource())

	rows, _ := c.Mapped(StopReporting("kept", "agent-9"), HooksSource())

	assert.Equal(t, []session.ShellBody{{Phase: ledgershell.End, ShellID: "gone", Status: ledgershell.Finished}},
		ShellRowsOf(t, rows))
	assert.Equal(t, []string{"kept", "main"}, c.St.LiveShells())
}

func TestMap_AnEventThatReportsNothingEndsNoShell(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(DelegatedCall("call-1", "sh-1"), HooksSource())

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, HooksSource())

	assert.Empty(t, ShellRowsOf(t, rows))
}

func TestMap_ANotificationWithoutAnEndIsALineOfTheShellNotItsEnd(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("watch")
	c.Mapped(BackgroundCall("call-1", "mon-1"), HooksSource())

	line := canonical.Event{Kind: canonical.HookUserPrompt, Shells: []canonical.ShellEvent{{ID: "mon-1", Note: "ERROR db down"}}}
	rows, _ := c.Mapped(line, HooksSource())
	assert.Equal(t, []session.ShellBody{{Phase: ledgershell.Note, ShellID: "mon-1", Tail: "ERROR db down"}}, ShellRowsOf(t, rows))
	c.Commit(rows...)
	shell, _ := c.St.ShellOf("mon-1")
	assert.True(t, shell.Live())

	other := canonical.Event{Kind: canonical.HookUserPrompt, Shells: []canonical.ShellEvent{{ID: "agent-9", Note: "x"}}}
	rows, _ = c.Mapped(other, HooksSource())
	assert.Empty(t, ShellRowsOf(t, rows), "a line of no shell of the chat's says nothing")
}

func TestMap_ANotificationsSummaryRidesItsEnd(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("serve it")
	c.Mapped(BackgroundCall("call-1", "sh-1"), HooksSource())

	rows, _ := c.Mapped(canonical.Event{
		Kind:   canonical.HookUserPrompt,
		Shells: []canonical.ShellEvent{{ID: "sh-1", Status: "finished", Summary: "Background command finished"}},
	}, HooksSource())

	assert.Equal(t, []session.ShellBody{{Phase: ledgershell.End, ShellID: "sh-1", Status: ledgershell.Finished, Summary: "Background command finished"}},
		ShellRowsOf(t, rows))
}

func TestMap_ANoticeNamingManyTasksEndsEachWithItsExitCode(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("serve them")
	for _, id := range []string{"sh-1", "sh-2", "sh-3"} {
		c.Mapped(BackgroundCall("call-"+id, id), HooksSource())
	}
	three, zero := 3, 0

	rows, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookUserPrompt,
		Shells: []canonical.ShellEvent{
			{ID: "sh-1", ExitCode: &three},
			{ID: "sh-2", ExitCode: &zero},
			{ID: "sh-3", Status: "stopped", ExitCode: &three},
			{ID: "agent-9", ExitCode: &three},
		},
	}, HooksSource())

	assert.Equal(t, []session.ShellBody{
		{Phase: ledgershell.End, ShellID: "sh-1", Status: ledgershell.Failed, ExitCode: &three},
		{Phase: ledgershell.End, ShellID: "sh-2", Status: ledgershell.Finished, ExitCode: &zero},
		{Phase: ledgershell.End, ShellID: "sh-3", Status: ledgershell.Stopped, ExitCode: &three},
	}, ShellRowsOf(t, rows))
}

func TestMap_ABackgroundedCommandStartsAShellOnce(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("serve it")

	rows, _ := c.Mapped(BackgroundCall("call-1", "sh-1"), HooksSource())

	require.Equal(t, []modelledger.Kind{modelledger.KindToolCall, modelledger.KindShell}, Kinds(rows))
	assert.Equal(t, turnID, rows[1].TurnID)
	assert.Equal(t, []session.ShellBody{{Phase: ledgershell.Start, ShellID: "sh-1", Kind: ledgershell.KindShell, Command: "npm run dev", Label: "Dev server"}},
		ShellRowsOf(t, rows))
	again, _ := c.Mapped(BackgroundCall("call-1", "sh-1"), HooksSource())
	assert.Empty(t, again)
	shell, ok := c.St.ShellOf("sh-1")
	require.True(t, ok)
	assert.True(t, shell.Live())
}

func TestMap_ACallThatIsNoCommandStartsNoShell(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("plan")
	ev := BackgroundCall("call-1", "7")
	ev.Tool.Kind = "plan"

	rows, _ := c.Mapped(ev, HooksSource())

	assert.Equal(t, []modelledger.Kind{modelledger.KindToolCall}, Kinds(rows))
}

func TestMap_ASubagentsBackgroundCommandRunsAsItsOwn(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")

	rows, _ := c.Mapped(DelegatedCall("call-1", "sh-1"), HooksSource())

	require.Len(t, ShellRowsOf(t, rows), 1)
	shell, ok := c.St.ShellOf("sh-1")
	require.True(t, ok)
	assert.Equal(t, "A", shell.Scope)
	assert.True(t, shell.Live())
}

func TestMap_AMonitorIsAShellOfItsOwnKind(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("watch the log")
	ev := BackgroundCall("call-1", "mon-1")
	ev.Tool.Target, ev.Tool.Title, ev.Tool.Cwd = "tail -f app.log", "Watch the log", "/work"
	ev.Tool.ShellKind, ev.Tool.ShellPersistent, ev.Tool.ShellTimeoutMS = "monitor", true, 300000

	rows, _ := c.Mapped(ev, HooksSource())

	assert.Equal(t, []session.ShellBody{{
		Phase: ledgershell.Start, ShellID: "mon-1", Kind: ledgershell.KindMonitor, Command: "tail -f app.log",
		Label: "Watch the log", Cwd: "/work", Persistent: true, TimeoutMS: 300000,
	}}, ShellRowsOf(t, rows))
}

func TestMap_ACommandBecomesAShellOnlyOnceItsProcessGetsInputAndEndsWithItsCall(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("serve it")
	rows, _ := c.Mapped(CommandPre(), HooksSource())
	c.Commit(rows...)
	assert.Empty(t, ShellRowsOf(t, rows), "a started command is no shell")

	rows, _ = c.Mapped(TerminalInput("item-1", "10527"), HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindShell}, Kinds(rows))
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, []session.ShellBody{{
		Phase: ledgershell.Start, ShellID: "item-1", Kind: ledgershell.KindShell, Command: "npm run dev", Cwd: "/work", Ref: "10527",
	}}, ShellRowsOf(t, rows))
	c.Commit(rows...)
	rows, _ = c.Mapped(TerminalInput("item-1", "10527"), HooksSource())
	assert.Empty(t, rows, "a second poll starts nothing")

	post := ToolEvent(canonical.HookToolPost, "item-1", "commandExecution")
	post.Tool.Kind, post.Tool.Output = "execute", strings.Repeat("x", 3000)+"\nlast line\n"
	code := 2
	post.Tool.ExitCode = &code
	rows, _ = c.Mapped(post, HooksSource())
	ends := ShellRowsOf(t, rows)
	require.Len(t, ends, 1)
	assert.Equal(t, session.ShellBody{
		Phase: ledgershell.End, ShellID: "item-1", Status: ledgershell.Failed, ExitCode: &code, Tail: ends[0].Tail,
	}, ends[0])
	assert.LessOrEqual(t, len(ends[0].Tail), ledgershell.TailBytes)
	assert.True(t, strings.HasSuffix(ends[0].Tail, "last line"))
}

func TestMap_InputToACommandThatIsNotOpenStartsNoShell(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("run")

	rows, _ := c.Mapped(TerminalInput("nothing", "9"), HooksSource())
	assert.Empty(t, rows, "no such command")

	pre := CommandPre()
	rows, _ = c.Mapped(pre, HooksSource())
	c.Commit(rows...)
	post := ToolEvent(canonical.HookToolPost, "item-1", "commandExecution")
	post.Tool.Kind = "execute"
	rows, _ = c.Mapped(post, HooksSource())
	c.Commit(rows...)
	rows, _ = c.Mapped(TerminalInput("item-1", "10527"), HooksSource())
	assert.Empty(t, rows, "a command that ended is no shell")
}

func TestMap_InputThatNamesOnlyTheProcessFindsItsOpenCommand(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("serve it")
	rows, _ := c.Mapped(CommandPre(), HooksSource())
	c.Commit(rows...)

	rows, _ = c.Mapped(TerminalInput("write-stdin-call", "10527"), HooksSource())

	assert.Equal(t, "item-1", ShellRowsOf(t, rows)[0].ShellID)
}

func TestMap_ACallInterruptedEndsItsShellStopped(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("serve it")
	rows, _ := c.Mapped(CommandPre(), HooksSource())
	c.Commit(rows...)
	rows, _ = c.Mapped(TerminalInput("item-1", "10527"), HooksSource())
	c.Commit(rows...)

	fail := ToolEvent(canonical.HookToolFail, "item-1", "commandExecution")
	fail.Tool.Kind, fail.Tool.Interrupted = "execute", true
	rows, _ = c.Mapped(fail, HooksSource())

	assert.Equal(t, ledgershell.Stopped, ShellRowsOf(t, rows)[0].Status)
}
