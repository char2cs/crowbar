package event

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func MapNested(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	refs ingest.Refs,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	scope := src.Scope
	switch ev.Kind {
	case canonical.HookPermission, canonical.HookElicitation:
		return MapAsk(st, ev, src, scope)
	case canonical.HookToolPre, canonical.HookToolPost, canonical.HookToolFail:
		rows, err := MapTool(st, ev, src, scope, refs)
		return rows, ingest.Effects{}, err
	case canonical.HookTurnStop, canonical.HookTurnFailed:
		rows, err := nestedEnd(st, ev, src, scope)
		return rows, ingest.Effects{}, err
	}
	return nil, ingest.Effects{}, nil
}

func nestedEnd(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
) (
	rows []modelledger.Row,
	err error,
) {
	turnID, ok := ingest.TurnFor(st, src, scope, "")
	if !ok {
		return nil, errNoTurn
	}
	known, seen := st.SubagentOf(scope)
	closed := !seen || !known.Status.Live()
	if ev.Message != "" && closed {
		row, err := modelledger.NewRow(ledgerrow.KindAssistantText, turnID, scope, message.AssistantText{
			MessageID: message.ReplyID(scope), Index: message.IndexComplete, Text: ev.Message,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if seen && !known.Status.Live() {
		return rows, nil
	}
	stop := ledgersubagent.Body{Phase: ledgersubagent.Stop, Result: ev.Message}
	if ev.Kind == canonical.HookTurnFailed {
		stop.Status = string(ledgersubagent.Failed)
	}
	row, err := modelledger.NewRow(ledgerrow.KindSubagent, turnID, scope, stop)
	return append(rows, row), err
}
