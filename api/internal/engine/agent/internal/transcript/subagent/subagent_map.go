package subagent

import (
	"fmt"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func MapSubagent(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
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
		turnID, _ := turn.For(st, src, "", ev.TurnID)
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
		turnID, _ = turn.For(st, src, "", ev.TurnID)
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
