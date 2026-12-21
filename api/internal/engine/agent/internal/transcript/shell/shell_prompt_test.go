package shell_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AReportOfWhatStillRunsEndsOnlyASubagentsMissingShell(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(mapfix.BackgroundCall("call-1", "main"), mapfix.HooksSource())
	c.Mapped(mapfix.DelegatedCall("call-2", "kept"), mapfix.HooksSource())
	c.Mapped(mapfix.DelegatedCall("call-3", "gone"), mapfix.HooksSource())

	rows, _ := c.Mapped(mapfix.StopReporting("kept", "agent-9"), mapfix.HooksSource())

	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "gone", Status: ledger.ShellFinished}},
		mapfix.ShellRowsOf(t, rows))
	assert.Equal(t, []string{"kept", "main"}, c.St.LiveShells())
}

func TestMap_AnEventThatReportsNothingEndsNoShell(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("delegate")
	c.Mapped(mapfix.DelegatedCall("call-1", "sh-1"), mapfix.HooksSource())

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, mapfix.HooksSource())

	assert.Empty(t, mapfix.ShellRowsOf(t, rows))
}

func TestMap_ANotificationWithoutAnEndIsALineOfTheShellNotItsEnd(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("watch")
	c.Mapped(mapfix.BackgroundCall("call-1", "mon-1"), mapfix.HooksSource())

	line := canonical.Event{Kind: canonical.HookUserPrompt, Shells: []canonical.ShellEvent{{ID: "mon-1", Note: "ERROR db down"}}}
	rows, _ := c.Mapped(line, mapfix.HooksSource())
	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellNote, ShellID: "mon-1", Tail: "ERROR db down"}}, mapfix.ShellRowsOf(t, rows))
	c.Commit(rows...)
	shell, _ := c.St.ShellOf("mon-1")
	assert.True(t, shell.Live())

	other := canonical.Event{Kind: canonical.HookUserPrompt, Shells: []canonical.ShellEvent{{ID: "agent-9", Note: "x"}}}
	rows, _ = c.Mapped(other, mapfix.HooksSource())
	assert.Empty(t, mapfix.ShellRowsOf(t, rows), "a line of no shell of the chat's says nothing")
}

func TestMap_ANotificationsSummaryRidesItsEnd(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("serve it")
	c.Mapped(mapfix.BackgroundCall("call-1", "sh-1"), mapfix.HooksSource())

	rows, _ := c.Mapped(canonical.Event{
		Kind:   canonical.HookUserPrompt,
		Shells: []canonical.ShellEvent{{ID: "sh-1", Status: "finished", Summary: "Background command finished"}},
	}, mapfix.HooksSource())

	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFinished, Summary: "Background command finished"}},
		mapfix.ShellRowsOf(t, rows))
}

func TestMap_ANoticeNamingManyTasksEndsEachWithItsExitCode(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("serve them")
	for _, id := range []string{"sh-1", "sh-2", "sh-3"} {
		c.Mapped(mapfix.BackgroundCall("call-"+id, id), mapfix.HooksSource())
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
	}, mapfix.HooksSource())

	assert.Equal(t, []session.ShellBody{
		{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFailed, ExitCode: &three},
		{Phase: ledger.ShellEnd, ShellID: "sh-2", Status: ledger.ShellFinished, ExitCode: &zero},
		{Phase: ledger.ShellEnd, ShellID: "sh-3", Status: ledger.ShellStopped, ExitCode: &three},
	}, mapfix.ShellRowsOf(t, rows))
}
