package stop

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func EndsText(
	kind string,
) bool {
	switch kind {
	case model.HookToolPre, model.HookSubagentPre, model.HookPermission, model.HookElicitation:
		return true
	}
	return false
}

func TextBefore(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
) (
	[]ledger.Row,
	error,
) {
	turnID, ok := turn.For(st, src, "", ev.TurnID)
	if !ok {
		return nil, nil
	}
	return answerRows(turnID, unsaid(st, turnID, src))
}

func answerRows(
	turnID string,
	said []delta.RowDraftText,
) (
	rows []ledger.Row,
	err error,
) {
	rows = make([]ledger.Row, 0, len(said))
	for _, answer := range said {
		row, err := ledger.NewRow(ledger.KindAssistantText, turnID, "",
			ledger.AssistantText{MessageID: answer.ID, Index: ledger.IndexComplete, Text: answer.Text})
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func closingRows(
	st ledger.State,
	turnID string,
	reply string,
	src row.Source,
) (
	[]ledger.Row,
	error,
) {
	return closeTurn(st, turnID, reply, src, nothingOutlives)
}

func closingRowsKeepingAnswerable(
	st ledger.State,
	turnID string,
	reply string,
	src row.Source,
) (
	[]ledger.Row,
	error,
) {
	return closeTurn(st, turnID, reply, src, answerableOutlives)
}

func closeTurn(
	st ledger.State,
	turnID string,
	reply string,
	src row.Source,
	outlives func(ledger.PendingAsk) bool,
) (
	[]ledger.Row,
	error,
) {
	said, last := withReply(st, turnID, reply, unsaid(st, turnID, src))
	rows, err := answerRows(turnID, said)
	if err != nil {
		return nil, err
	}
	thoughts, err := thoughtRows(st, turnID, last, said, src.Live.Reasoning)
	if err != nil {
		return nil, err
	}
	rows = append(rows, thoughts...)
	abandoned, err := abandonAsks(st, turnID, outlives)
	return append(rows, abandoned...), err
}

func unsaid(
	st ledger.State,
	turnID string,
	src row.Source,
) (
	out []delta.RowDraftText,
) {
	for _, answer := range src.Live.Answers {
		if answer.TurnID != turnID || answer.Scope != "" {
			continue
		}
		recorded := st.HasChunk("", answer.ID, ledger.IndexComplete)
		if recorded && !src.EndsAtAction {
			continue
		}
		if recorded {
			answer.Text = st.WholeText("", answer.ID) + answer.Text
		}
		out = append(out, answer)
	}
	return out
}

func thoughtRows(
	st ledger.State,
	turnID string,
	last string,
	said []delta.RowDraftText,
	thoughts []delta.RowDraftText,
) (
	rows []ledger.Row,
	err error,
) {
	named := map[string]struct{}{}
	for _, answer := range said {
		named[answer.ID] = struct{}{}
	}
	var order []string
	text := map[string]string{}
	for _, thought := range thoughts {
		if thought.TurnID != turnID {
			continue
		}
		id := thoughtTarget(st, turnID, last, named, thought)
		if _, seen := text[id]; !seen {
			order = append(order, id)
		}
		text[id] = thought.Text
	}
	rows = make([]ledger.Row, 0, len(order))
	for _, id := range order {
		row, err := ledger.NewRow(ledger.KindReasoning, turnID, "", ledger.Reasoning{MessageID: id, Text: text[id]})
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func thoughtTarget(
	st ledger.State,
	turnID string,
	last string,
	named map[string]struct{},
	thought delta.RowDraftText,
) string {
	of, recorded := st.MessageTurn("", thought.ID)
	_, isNamed := named[thought.ID]
	recordedHere := recorded && of == turnID
	if isNamed || recordedHere {
		return thought.ID
	}
	return last
}
