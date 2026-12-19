package subagent

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func SpawnRows(
	st ledger.State,
	call ledger.ToolCall,
	turnID string,
) (
	[]ledger.Row,
	error,
) {
	if call.Kind != ledger.ToolKindSubagent {
		return nil, nil
	}
	spawned, seen := st.SpawnedBy(call.ToolID)
	switch {
	case call.Phase == ledger.ToolPre && !seen:
		row, err := ledger.NewRow(ledger.KindSubagent, turnID, "", ledger.SubagentBody{
			Phase: ledger.SubagentStart, SpawnToolID: call.ToolID, Title: call.Title,
		})
		return []ledger.Row{row}, err
	case call.SpawnsScope != "" && (spawned.Scope != call.SpawnsScope || !seen):
		row, err := ledger.NewRow(ledger.KindSubagent, turnID, call.SpawnsScope, ledger.SubagentBody{
			Phase: ledger.SubagentBound, SpawnToolID: call.ToolID, Title: call.Title,
		})
		return []ledger.Row{row}, err
	case call.Phase == ledger.ToolFail && seen && spawned.Status == ledger.SubagentStarting:
		row, err := ledger.NewRow(ledger.KindSubagent, spawned.TurnID, "", ledger.SubagentBody{
			Phase: ledger.SubagentStop, SpawnToolID: call.ToolID, Status: string(ledger.SubagentFailed),
		})
		return []ledger.Row{row}, err
	}
	return nil, nil
}
