package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func scopeOf(
	call *ledger.ToolCall,
	tool *modeltool.Event,
) {
	if tool.Kind == ledger.ToolKindSubagent {
		call.SpawnsScope = tool.SpawnsScope
		return
	}
	call.AddressesScope = tool.AddressesScope
}

func boundScope(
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
