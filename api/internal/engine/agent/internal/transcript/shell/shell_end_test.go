package shell_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AShellEndsByItsStopOrItsNotificationAndByNothingElse(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("serve it")
	c.Mapped(mapfix.BackgroundCall("call-1", "sh-1"), mapfix.HooksSource())
	c.Mapped(mapfix.BackgroundCall("call-2", "sh-2"), mapfix.HooksSource())

	stop := mapfix.ToolEvent(canonical.HookToolPost, "call-3", "stop")
	stop.Tool.Kind, stop.Tool.StopsShell = "meta", "sh-1"
	rows, _ := c.Mapped(stop, mapfix.HooksSource())
	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellStopped}},
		mapfix.ShellRowsOf(t, rows))

	rows, _ = c.Mapped(mapfix.ShellEnded("sh-2", "failed"), mapfix.HooksSource())
	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-2", Status: ledger.ShellFailed}},
		mapfix.ShellRowsOf(t, rows))

	for _, ev := range []canonical.Event{mapfix.ShellEnded("sh-1", "finished"), mapfix.ShellEnded("sh-2", "finished"), mapfix.ShellEnded("agent-9", "finished")} {
		rows, _ = c.Mapped(ev, mapfix.HooksSource())
		assert.Empty(t, mapfix.ShellRowsOf(t, rows), "an ended or unknown task ends nothing")
	}
}

func TestMap_AnUnknownEndStatusReadsFinished(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("serve it")
	c.Mapped(mapfix.BackgroundCall("call-1", "sh-1"), mapfix.HooksSource())

	rows, _ := c.Mapped(mapfix.ShellEnded("sh-1", "gone"), mapfix.HooksSource())

	assert.Equal(t, []session.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFinished}},
		mapfix.ShellRowsOf(t, rows))
}
