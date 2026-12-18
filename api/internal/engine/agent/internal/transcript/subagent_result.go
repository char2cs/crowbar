package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
)

func mapHandBack(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
) (
	[]ledger.Row,
	error,
) {
	rows, err := resultRows(st, ev.Subagent, src)
	if err != nil {
		return nil, err
	}
	src.Prompt = RowPrompt{}
	opened, err := openProviderTurn(st, ev.TurnID, src)
	return append(rows, opened...), err
}

func resultRows(
	st ledger.State,
	sub *subagent.Event,
	src RowSource,
) (
	rows []ledger.Row,
	err error,
) {
	if sub == nil || sub.ID == "" {
		return nil, nil
	}
	known, seen := st.SubagentOf(sub.ID)
	if known.Result != "" {
		return nil, nil
	}
	turnID := known.TurnID
	if !seen {
		turnID, _ = turnFor(st, src, "", "")
		if rows, err = started(turnID, sub); err != nil {
			return nil, err
		}
	}
	row, err := ledger.NewRow(ledger.KindSubagent, turnID, sub.ID, ended(ledger.SubagentResult, sub))
	return append(rows, row), err
}
