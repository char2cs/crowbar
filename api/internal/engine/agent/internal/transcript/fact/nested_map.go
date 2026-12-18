package fact

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func MapNested(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	refs payload.Refs,
) (
	[]ledger.Row,
	row.Effects,
	error,
) {
	scope := src.Scope
	switch ev.Kind {
	case model.HookPermission, model.HookElicitation:
		return MapAsk(st, ev, src, scope)
	case model.HookToolPre, model.HookToolPost, model.HookToolFail:
		rows, err := MapTool(st, ev, src, scope, refs)
		return rows, row.Effects{}, err
	case model.HookTurnStop, model.HookTurnFailed:
		rows, err := nestedEnd(st, ev, src, scope)
		return rows, row.Effects{}, err
	}
	return nil, row.Effects{}, nil
}

func nestedEnd(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	scope string,
) (
	rows []ledger.Row,
	err error,
) {
	turnID, ok := turn.For(st, src, scope, "")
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
	if ev.Kind == model.HookTurnFailed {
		stop.Status = string(ledger.SubagentFailed)
	}
	row, err := ledger.NewRow(ledger.KindSubagent, turnID, scope, stop)
	return append(rows, row), err
}
