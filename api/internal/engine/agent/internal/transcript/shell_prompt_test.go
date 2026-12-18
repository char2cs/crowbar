package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

func TestMap_AReportOfWhatStillRunsEndsOnlyASubagentsMissingShell(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("delegate")
	c.mapped(backgroundCall("call-1", "main"), hooksSource())
	c.mapped(delegatedCall("call-2", "kept"), hooksSource())
	c.mapped(delegatedCall("call-3", "gone"), hooksSource())

	rows, _ := c.mapped(stopReporting("kept", "agent-9"), hooksSource())

	assert.Equal(t, []ledger.ShellBody{{Phase: ledger.ShellEnd, ShellID: "gone", Status: ledger.ShellFinished}},
		shellRowsOf(t, rows))
	assert.Equal(t, []string{"kept", "main"}, c.st.LiveShells())
}

func TestMap_AnEventThatReportsNothingEndsNoShell(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("delegate")
	c.mapped(delegatedCall("call-1", "sh-1"), hooksSource())

	rows, _ := c.mapped(canonical.Event{Kind: hook.TurnStop}, hooksSource())

	assert.Empty(t, shellRowsOf(t, rows))
}

func TestMap_ANotificationWithoutAnEndIsALineOfTheShellNotItsEnd(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("watch")
	c.mapped(backgroundCall("call-1", "mon-1"), hooksSource())

	line := canonical.Event{Kind: hook.UserPrompt, Shells: []canonical.ShellEvent{{ID: "mon-1", Note: "ERROR db down"}}}
	rows, _ := c.mapped(line, hooksSource())
	assert.Equal(t, []ledger.ShellBody{{Phase: ledger.ShellNote, ShellID: "mon-1", Tail: "ERROR db down"}}, shellRowsOf(t, rows))
	c.commit(rows...)
	shell, _ := c.st.ShellOf("mon-1")
	assert.True(t, shell.Live())

	other := canonical.Event{Kind: hook.UserPrompt, Shells: []canonical.ShellEvent{{ID: "agent-9", Note: "x"}}}
	rows, _ = c.mapped(other, hooksSource())
	assert.Empty(t, shellRowsOf(t, rows), "a line of no shell of the chat's says nothing")
}

func TestMap_ANotificationsSummaryRidesItsEnd(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("serve it")
	c.mapped(backgroundCall("call-1", "sh-1"), hooksSource())

	rows, _ := c.mapped(canonical.Event{
		Kind:   hook.UserPrompt,
		Shells: []canonical.ShellEvent{{ID: "sh-1", Status: "finished", Summary: "Background command finished"}},
	}, hooksSource())

	assert.Equal(t, []ledger.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFinished, Summary: "Background command finished"}},
		shellRowsOf(t, rows))
}

func TestMap_ANoticeNamingManyTasksEndsEachWithItsExitCode(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("serve them")
	for _, id := range []string{"sh-1", "sh-2", "sh-3"} {
		c.mapped(backgroundCall("call-"+id, id), hooksSource())
	}
	three, zero := 3, 0

	rows, _ := c.mapped(canonical.Event{
		Kind: hook.UserPrompt,
		Shells: []canonical.ShellEvent{
			{ID: "sh-1", ExitCode: &three},
			{ID: "sh-2", ExitCode: &zero},
			{ID: "sh-3", Status: "stopped", ExitCode: &three},
			{ID: "agent-9", ExitCode: &three},
		},
	}, hooksSource())

	assert.Equal(t, []ledger.ShellBody{
		{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFailed, ExitCode: &three},
		{Phase: ledger.ShellEnd, ShellID: "sh-2", Status: ledger.ShellFinished, ExitCode: &zero},
		{Phase: ledger.ShellEnd, ShellID: "sh-3", Status: ledger.ShellStopped, ExitCode: &three},
	}, shellRowsOf(t, rows))
}
