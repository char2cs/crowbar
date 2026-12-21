package subagent

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func ScopeOf(
	call *session.ToolCall,
	tool *modeltool.Event,
) {
	if tool.Kind == ledger.ToolKindSubagent {
		call.SpawnsScope = tool.SpawnsScope
		return
	}
	call.AddressesScope = tool.AddressesScope
}

func BoundScope(
	rows []modelledger.Row,
) string {
	for _, row := range rows {
		if row.Kind != ledger.KindSubagent || row.Scope == "" {
			continue
		}
		body, err := modelledger.DecodeBody[ledger.SubagentBody](row)
		binds := body.Phase == ledger.SubagentBound || body.Phase == ledger.SubagentStart
		if err == nil && binds {
			return row.Scope
		}
	}
	return ""
}
