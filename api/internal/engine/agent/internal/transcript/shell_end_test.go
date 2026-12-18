package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

func TestMap_AShellEndsByItsStopOrItsNotificationAndByNothingElse(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("serve it")
	c.mapped(backgroundCall("call-1", "sh-1"), hooksSource())
	c.mapped(backgroundCall("call-2", "sh-2"), hooksSource())

	stop := toolEvent(hook.ToolPost, "call-3", "stop")
	stop.Tool.Kind, stop.Tool.StopsShell = "meta", "sh-1"
	rows, _ := c.mapped(stop, hooksSource())
	assert.Equal(t, []ledger.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellStopped}},
		shellRowsOf(t, rows))

	rows, _ = c.mapped(shellEnded("sh-2", "failed"), hooksSource())
	assert.Equal(t, []ledger.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-2", Status: ledger.ShellFailed}},
		shellRowsOf(t, rows))

	for _, ev := range []canonical.Event{shellEnded("sh-1", "finished"), shellEnded("sh-2", "finished"), shellEnded("agent-9", "finished")} {
		rows, _ = c.mapped(ev, hooksSource())
		assert.Empty(t, shellRowsOf(t, rows), "an ended or unknown task ends nothing")
	}
}

func TestMap_AnUnknownEndStatusReadsFinished(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("serve it")
	c.mapped(backgroundCall("call-1", "sh-1"), hooksSource())

	rows, _ := c.mapped(shellEnded("sh-1", "gone"), hooksSource())

	assert.Equal(t, []ledger.ShellBody{{Phase: ledger.ShellEnd, ShellID: "sh-1", Status: ledger.ShellFinished}},
		shellRowsOf(t, rows))
}
