package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

func mapNested(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
	refs PayloadRefs,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	scope := src.Scope
	switch ev.Kind {
	case hook.Permission, hook.Elicitation:
		return mapAsk(st, ev, src, scope)
	case hook.ToolPre, hook.ToolPost, hook.ToolFail:
		rows, err := mapTool(st, ev, src, scope, refs)
		return rows, RowEffects{}, err
	case hook.TurnStop, hook.TurnFailed:
		rows, err := nestedEnd(st, ev, src, scope)
		return rows, RowEffects{}, err
	}
	return nil, RowEffects{}, nil
}

func nestedEnd(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
	scope string,
) (
	rows []ledger.Row,
	err error,
) {
	turnID, ok := turnFor(st, src, scope, "")
	if !ok {
		return nil, errNoTurn
	}
	known, seen := st.SubagentOf(scope)
	closed := !seen || !known.Status.Live()
	if ev.Message != "" && closed {
		row, err := ledger.NewRow(ledger.KindAssistantText, turnID, scope, ledger.AssistantText{
			MessageID: ledger.ReplyID(scope), Index: ledger.IndexComplete, Text: ev.Message,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if seen && !known.Status.Live() {
		return rows, nil
	}
	stop := ledger.SubagentBody{Phase: ledger.SubagentStop, Result: ev.Message}
	if ev.Kind == hook.TurnFailed {
		stop.Status = string(ledger.SubagentFailed)
	}
	row, err := ledger.NewRow(ledger.KindSubagent, turnID, scope, stop)
	return append(rows, row), err
}
