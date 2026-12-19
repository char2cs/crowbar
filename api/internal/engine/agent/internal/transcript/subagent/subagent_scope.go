package subagent

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func ScopeOf(
	call *ledger.ToolCall,
	tool *model.ToolEvent,
) {
	if tool.Kind == ledger.ToolKindSubagent {
		call.SpawnsScope = tool.SpawnsScope
		return
	}
	call.AddressesScope = tool.AddressesScope
}

func BoundScope(
	rows []ledger.Row,
) string {
	for _, row := range rows {
		if row.Kind != ledger.KindSubagent || row.Scope == "" {
			continue
		}
		body, err := ledger.DecodeBody[ledger.SubagentBody](row)
		binds := body.Phase == ledger.SubagentBound || body.Phase == ledger.SubagentStart
		if err == nil && binds {
			return row.Scope
		}
	}
	return ""
}
