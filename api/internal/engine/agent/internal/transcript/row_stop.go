package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func mapStop(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	if rows, ok, err := compactionEnd(st, ev.TurnID); ok || err != nil {
		return rows, RowEffects{}, err
	}
	end := ledger.TurnEnded{
		Status: string(stopStatus(ev.TurnStatus)), Effort: ev.Effort,
		Diff: lastText(src.Live.Diff, ""), ProviderTurnID: ev.TurnID,
	}
	turnID, ended, _, err := ledger.EndTurnOf(st, src.RunnerID, ev.TurnID, end)
	if err != nil {
		return nil, RowEffects{}, err
	}
	closing := closingRows
	if st.SubagentRunning() {
		closing = closingRowsKeepingAnswerable
	}
	rows, err := closing(st, turnID, ev.Message, src)
	if err != nil {
		return nil, RowEffects{}, err
	}
	rows = append(rows, ended...)
	compacted, err := compactionEndedWith(st, turnID)
	if err != nil {
		return nil, RowEffects{}, err
	}
	return append(rows, compacted...), RowEffects{Ended: turnID}, nil
}

func mapIdle(
	st ledger.State,
	src RowSource,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	turnID, rows, closes, err := ledger.EndTurnOf(st, src.RunnerID, "", ledger.TurnEnded{
		Status: string(ledger.TurnStatusDone), Reason: ledger.ReasonProviderIdle,
	})
	if err != nil {
		return nil, RowEffects{}, err
	}
	if closes {
		return idleClosing(st, turnID, rows, src)
	}
	if _, running := st.RunningTurn(); running || src.Channel == session.ChannelAPI {
		return nil, RowEffects{}, nil
	}
	settled, err := ledger.SettleUntaken(st, func(p ledger.Prompt) bool {
		return p.RunnerID == src.RunnerID
	}, src.Command)
	return settled, RowEffects{}, err
}

func idleClosing(
	st ledger.State,
	turnID string,
	ended []ledger.Row,
	src RowSource,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	closing, err := closingRows(st, turnID, "", src)
	if err != nil {
		return nil, RowEffects{}, err
	}
	return append(closing, ended...), RowEffects{Ended: turnID}, nil
}

func lastText(
	texts []RowDraftText,
	turnID string,
) (
	out string,
) {
	for _, text := range texts {
		if turnID == "" || text.TurnID == turnID {
			out = text.Text
		}
	}
	return out
}

func nothingOutlives(
	ledger.PendingAsk,
) bool {
	return false
}

func answerableOutlives(
	ask ledger.PendingAsk,
) bool {
	return ask.Answerable
}

func abandonAsks(
	st ledger.State,
	turnID string,
	outlives func(ledger.PendingAsk) bool,
) (
	rows []ledger.Row,
	err error,
) {
	for _, ask := range st.PendingAsks() {
		if ask.TurnID != turnID || outlives(ask) {
			continue
		}
		resolved, err := ledger.ResolveAsk(st, ask.AskID, ledger.ResolutionAbandoned, nil)
		if err != nil {
			return nil, err
		}
		rows = append(rows, resolved...)
	}
	return rows, nil
}

func Salvage(
	st ledger.State,
	answers []RowDraftText,
) (
	rows []ledger.Row,
	err error,
) {
	for _, answer := range answers {
		if answer.TurnID == "" || st.HasChunk(answer.Scope, answer.ID, ledger.IndexComplete) {
			continue
		}
		row, err := ledger.NewRow(ledger.KindAssistantText, answer.TurnID, answer.Scope,
			ledger.AssistantText{MessageID: answer.ID, Index: ledger.IndexComplete, Text: answer.Text})
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}
