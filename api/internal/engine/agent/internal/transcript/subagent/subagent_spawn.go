package subagent

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func SpawnRows(
	st modelledger.State,
	call session.ToolCall,
	turnID string,
) (
	[]modelledger.Row,
	error,
) {
	if call.Kind != ledger.ToolKindSubagent {
		return nil, nil
	}
	spawned, seen := st.SpawnedBy(call.ToolID)
	switch {
	case call.Phase == ledger.ToolPre && !seen:
		row, err := modelledger.NewRow(ledger.KindSubagent, turnID, "", ledger.SubagentBody{
			Phase: ledger.SubagentStart, SpawnToolID: call.ToolID, Title: call.Title,
		})
		return []modelledger.Row{row}, err
	case call.SpawnsScope != "" && (spawned.Scope != call.SpawnsScope || !seen):
		row, err := modelledger.NewRow(ledger.KindSubagent, turnID, call.SpawnsScope, ledger.SubagentBody{
			Phase: ledger.SubagentBound, SpawnToolID: call.ToolID, Title: call.Title,
		})
		return []modelledger.Row{row}, err
	case call.Phase == ledger.ToolFail && seen && spawned.Status == ledger.SubagentStarting:
		row, err := modelledger.NewRow(ledger.KindSubagent, spawned.TurnID, "", ledger.SubagentBody{
			Phase: ledger.SubagentStop, SpawnToolID: call.ToolID, Status: string(ledger.SubagentFailed),
		})
		return []modelledger.Row{row}, err
	}
	return nil, nil
}
