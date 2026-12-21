package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestMap_AReportOfWhatStillRunsEndsOnlyASubagentsMissingShell(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(BackgroundCall("call-1", "main"), HooksSource())
	c.Mapped(DelegatedCall("call-2", "kept"), HooksSource())
	c.Mapped(DelegatedCall("call-3", "gone"), HooksSource())

	rows, _ := c.Mapped(StopReporting("kept", "agent-9"), HooksSource())

	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "gone", Status: ledger.ShellFinished}},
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
	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellNote, ShellID: "mon-1", Tail: "ERROR db down"}}, ShellRowsOf(t, rows))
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

	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFinished, Summary: "Background command finished"}},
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
		{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFailed, ExitCode: &three},
		{Phase: ledger.ShellEnd, ShellID: "sh-2", Status: ledger.ShellFinished, ExitCode: &zero},
		{Phase: ledger.ShellEnd, ShellID: "sh-3", Status: ledger.ShellStopped, ExitCode: &three},
	}, ShellRowsOf(t, rows))
}
