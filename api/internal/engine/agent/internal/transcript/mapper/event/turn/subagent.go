package turn

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
	row, err := modelledger.NewRow(ledger.KindSubagent, turnID, sub.ID, ended(ledger.SubagentStop, sub))
	return append(rows, row), err
}

func resumed(
	known ledger.Subagent,
) (
	rows []modelledger.Row,
	err error,
) {
	if known.Status.Live() {
		return nil, nil
	}
	if known.Result != "" {
		said, err := modelledger.NewRow(ledger.KindAssistantText, known.TurnID, known.Scope, ledger.AssistantText{
			MessageID: fmt.Sprintf("%s-%d", ledger.ReplyID(known.Scope), known.EndSeq),
			Index:     ledger.IndexComplete, Text: known.Result,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, said)
	}
	row, err := modelledger.NewRow(ledger.KindSubagent, known.TurnID, known.Scope, ledger.SubagentBody{Phase: ledger.SubagentResume})
	return append(rows, row), err
}

func started(
	turnID string,
	sub *subagent.Event,
) (
	[]modelledger.Row,
	error,
) {
	row, err := modelledger.NewRow(ledger.KindSubagent, turnID, sub.ID, ledger.SubagentBody{
		Phase: ledger.SubagentStart, Type: sub.AgentType, Title: sub.Title,
	})
	return []modelledger.Row{row}, err
}

func ended(
	phase string,
	sub *subagent.Event,
) (
	body ledger.SubagentBody,
) {
	body = ledger.SubagentBody{Phase: phase, Type: sub.AgentType, Status: sub.Status, Result: sub.Result}
	if usage := sub.Usage; usage != nil {
		body.Usage = &ledger.SubagentUsage{Tokens: usage.Tokens, ToolUses: usage.ToolUses, DurationMs: usage.DurationMs}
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
	row, err := modelledger.NewRow(ledger.KindSubagent, turnID, sub.ID, ended(ledger.SubagentResult, sub))
	return append(rows, row), err
}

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
