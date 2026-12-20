package subagent

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func MapHandBack(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
) (
	[]modelledger.Row,
	error,
) {
	rows, err := resultRows(st, ev.Subagent, src)
	if err != nil {
		return nil, err
	}
	src.Prompt = row.Prompt{}
	opened, err := turn.OpenProviderTurn(st, ev.TurnID, src)
	return append(rows, opened...), err
}

func resultRows(
	st modelledger.State,
	sub *subagent.Event,
	src row.Source,
) (
	rows []modelledger.Row,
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
		turnID, _ = turn.For(st, src, "", "")
		if rows, err = started(turnID, sub); err != nil {
			return nil, err
		}
	}
	row, err := modelledger.NewRow(ledger.KindSubagent, turnID, sub.ID, ended(ledger.SubagentResult, sub))
	return append(rows, row), err
}
