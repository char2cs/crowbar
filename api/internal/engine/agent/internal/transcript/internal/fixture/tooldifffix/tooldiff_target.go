package tooldifffix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func StartedTool(
	t *testing.T,
	tool *model.ToolEvent,
) ledger.ToolCall {
	t.Helper()
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookToolPre, Tool: tool}, mapfix.HooksSource())
	return mapfix.BodyOf[ledger.ToolCall](t, rows[0])
}
