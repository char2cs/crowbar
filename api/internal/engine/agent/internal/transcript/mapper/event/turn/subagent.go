package turn

import (
	"fmt"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func MapSubagent(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
) (
	rows []modelledger.Row,
	err error,
) {
	if ev.Subagent == nil || ev.Subagent.ID == "" {
		return nil, nil
	}
	sub := ev.Subagent
	known, seen := st.SubagentOf(sub.ID)
	if ev.Kind == canonical.HookSubagentPre && !seen {
		turnID, _ := ingest.TurnFor(st, src, "", ev.TurnID)
		return started(turnID, sub)
	}
	if ev.Kind == canonical.HookSubagentPre {
		return resumed(known)
	}
	finished := seen && !known.Status.Live()
	untyped := !seen && sub.AgentType == ""
	if finished || untyped {
		return nil, nil
	}
	turnID := known.TurnID
	if !seen {
		turnID, _ = ingest.TurnFor(st, src, "", ev.TurnID)
		if rows, err = started(turnID, sub); err != nil {
			return nil, err
		}
	}
	row, err := modelledger.NewRow(ledgerrow.KindSubagent, turnID, sub.ID, ended(ledgersubagent.Stop, sub))
	rows = append(rows, row)
	if err != nil || !ev.OwesTurn {
		return rows, err
	}
	owed, err := owedRows(st)
	return append(rows, owed...), err
}

func owedRows(
	st modelledger.State,
) (
	[]modelledger.Row,
	error,
) {
	_, running := st.RunningTurn()
	if running {
		return nil, nil
	}
	row, err := modelledger.NewRow(ledgerrow.KindTurnOwed, "", "", ledgerturn.Owed{Owed: true})
	return []modelledger.Row{row}, err
}

func resumed(
	known ledgersubagent.Agent,
) (
	rows []modelledger.Row,
	err error,
) {
	if known.Status.Live() {
		return nil, nil
	}
	if known.Result != "" {
		said, err := modelledger.NewRow(ledgerrow.KindAssistantText, known.TurnID, known.Scope, ledgermessage.AssistantText{
			MessageID: fmt.Sprintf("%s-%d", ledgermessage.ReplyID(known.Scope), known.EndSeq),
			Index:     ledgermessage.IndexComplete, Text: known.Result,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, said)
	}
	row, err := modelledger.NewRow(ledgerrow.KindSubagent, known.TurnID, known.Scope, ledgersubagent.Body{Phase: ledgersubagent.Resume})
	return append(rows, row), err
}

func started(
	turnID string,
	sub *subagent.Event,
) (
	[]modelledger.Row,
	error,
) {
	row, err := modelledger.NewRow(ledgerrow.KindSubagent, turnID, sub.ID, ledgersubagent.Body{
		Phase: ledgersubagent.Start, Type: sub.AgentType, Title: sub.Title,
	})
	return []modelledger.Row{row}, err
}

func ended(
	phase string,
	sub *subagent.Event,
) (
	body ledgersubagent.Body,
) {
	body = ledgersubagent.Body{Phase: phase, Type: sub.AgentType, Status: sub.Status, Result: sub.Result}
	if usage := sub.Usage; usage != nil {
		body.Usage = &ledgersubagent.Usage{Tokens: usage.Tokens, ToolUses: usage.ToolUses, DurationMs: usage.DurationMs}
	}
	return body
}

func MapHandBack(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	rows, err := resultRows(st, ev.Subagent, src)
	if err != nil {
		return nil, err
	}
	src.Prompt = ingest.Prompt{}
	opened, err := OpenProviderTurn(st, ev.TurnID, src)
	return append(rows, opened...), err
}

func resultRows(
	st modelledger.State,
	sub *subagent.Event,
	src ingest.Source,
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
		turnID, _ = ingest.TurnFor(st, src, "", "")
		if rows, err = started(turnID, sub); err != nil {
			return nil, err
		}
	}
	row, err := modelledger.NewRow(ledgerrow.KindSubagent, turnID, sub.ID, ended(ledgersubagent.Result, sub))
	return append(rows, row), err
}

func ScopeOf(
	call *session.ToolCall,
	tool *modeltool.Event,
) {
	if tool.Kind == ledgertool.KindSubagent {
		call.SpawnsScope = tool.SpawnsScope
		return
	}
	call.AddressesScope = tool.AddressesScope
}

func BoundScope(
	rows []modelledger.Row,
) string {
	for _, row := range rows {
		if row.Kind != ledgerrow.KindSubagent || row.Scope == "" {
			continue
		}
		body, err := modelledger.DecodeBody[ledgersubagent.Body](row)
		binds := body.Phase == ledgersubagent.Bound || body.Phase == ledgersubagent.Start
		if err == nil && binds {
			return row.Scope
		}
	}
	return ""
}

func SpawnRows(
	st modelledger.State,
	call session.ToolCall,
	turnID string,
) (
	[]modelledger.Row,
	error,
) {
	if call.Kind != ledgertool.KindSubagent {
		return nil, nil
	}
	spawned, seen := st.SpawnedBy(call.ToolID)
	switch {
	case call.Phase == ledgertool.Pre && !seen:
		row, err := modelledger.NewRow(ledgerrow.KindSubagent, turnID, "", ledgersubagent.Body{
			Phase: ledgersubagent.Start, SpawnToolID: call.ToolID, Title: call.Title,
		})
		return []modelledger.Row{row}, err
	case call.SpawnsScope != "" && (spawned.Scope != call.SpawnsScope || !seen):
		row, err := modelledger.NewRow(ledgerrow.KindSubagent, turnID, call.SpawnsScope, ledgersubagent.Body{
			Phase: ledgersubagent.Bound, SpawnToolID: call.ToolID, Title: call.Title,
		})
		return []modelledger.Row{row}, err
	case call.Phase == ledgertool.Fail && seen && spawned.Status == ledgersubagent.Starting:
		row, err := modelledger.NewRow(ledgerrow.KindSubagent, spawned.TurnID, "", ledgersubagent.Body{
			Phase: ledgersubagent.Stop, SpawnToolID: call.ToolID, Status: string(ledgersubagent.Failed),
		})
		return []modelledger.Row{row}, err
	}
	return nil, nil
}
