package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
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
	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellStopped}},
		ShellRowsOf(t, rows))

	rows, _ = c.Mapped(ShellEnded("sh-2", "failed"), HooksSource())
	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-2", Status: ledger.ShellFailed}},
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

	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFinished}},
		ShellRowsOf(t, rows))
}
