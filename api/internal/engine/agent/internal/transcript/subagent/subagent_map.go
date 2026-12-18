package subagent

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func MapSubagent(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
) (
	rows []ledger.Row,
	err error,
) {
	if ev.Subagent == nil || ev.Subagent.ID == "" {
		return nil, nil
	}
	sub := ev.Subagent
	known, seen := st.SubagentOf(sub.ID)
	if ev.Kind == model.HookSubagentPre && !seen {
		turnID, _ := turn.For(st, src, "", ev.TurnID)
		return started(turnID, sub)
	}
	if ev.Kind == model.HookSubagentPre {
		return resumed(known)
	}
	finished := seen && !known.Status.Live()
	untyped := !seen && sub.AgentType == ""
	if finished || untyped {
		return nil, nil
	}
	turnID := known.TurnID
	if !seen {
		turnID, _ = turn.For(st, src, "", ev.TurnID)
		if rows, err = started(turnID, sub); err != nil {
			return nil, err
		}
	}
	row, err := ledger.NewRow(ledger.KindSubagent, turnID, sub.ID, ended(ledger.SubagentStop, sub))
	return append(rows, row), err
}

func resumed(
	known ledger.Subagent,
) (
	rows []ledger.Row,
	err error,
) {
	if known.Status.Live() {
		return nil, nil
	}
	if known.Result != "" {
		said, err := ledger.NewRow(ledger.KindAssistantText, known.TurnID, known.Scope, ledger.AssistantText{
			MessageID: fmt.Sprintf("%s-%d", ledger.ReplyID(known.Scope), known.EndSeq),
			Index:     ledger.IndexComplete, Text: known.Result,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, said)
	}
	row, err := ledger.NewRow(ledger.KindSubagent, known.TurnID, known.Scope, ledger.SubagentBody{Phase: ledger.SubagentResume})
	return append(rows, row), err
}

func started(
	turnID string,
	sub *model.SubagentEvent,
) (
	[]ledger.Row,
	error,
) {
	row, err := ledger.NewRow(ledger.KindSubagent, turnID, sub.ID, ledger.SubagentBody{
		Phase: ledger.SubagentStart, Type: sub.AgentType, Title: sub.Title,
	})
	return []ledger.Row{row}, err
}

func ended(
	phase string,
	sub *model.SubagentEvent,
) (
	body ledger.SubagentBody,
) {
	body = ledger.SubagentBody{Phase: phase, Type: sub.AgentType, Status: sub.Status, Result: sub.Result}
	if usage := sub.Usage; usage != nil {
		body.Usage = &ledger.SubagentUsage{Tokens: usage.Tokens, ToolUses: usage.ToolUses, DurationMs: usage.DurationMs}
	}
	return body
}
