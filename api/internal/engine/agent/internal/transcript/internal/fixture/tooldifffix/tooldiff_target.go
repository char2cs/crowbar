package tooldifffix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func StartedTool(
	t *testing.T,
	tool *modeltool.Event,
) session.ToolCall {
	t.Helper()
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPre, Tool: tool}, mapfix.HooksSource())
	return mapfix.BodyOf[session.ToolCall](t, rows[0])
}
