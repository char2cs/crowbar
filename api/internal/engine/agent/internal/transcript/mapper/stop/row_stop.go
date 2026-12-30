package stop

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

func MapStop(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	if rows, ok, err := compactionEnd(st, ev.TurnID); ok || err != nil {
		return rows, ingest.Effects{}, err
	}
	end := ledgerturn.Ended{
		Status: string(ingest.StopStatus(ev.TurnStatus)), Effort: ev.Effort,
		Diff: LastText(src.Live.Diff, ""), ProviderTurnID: ev.TurnID,
	}
	turnID, ended, _, err := ledger.EndTurnOf(st, src.RunnerID, ev.TurnID, end)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	closing := closingRows
	if st.SubagentRunning() {
		closing = closingRowsKeepingAnswerable
	}
	rows, err := closing(st, turnID, ev.Message, src)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	rows = append(rows, ended...)
	compacted, err := compactionEndedWith(st, turnID)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	left, err := leftRunning(st, turnID, ev.LeavesRunning)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	owed, err := stillOwed(ev)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	return slices.Concat(rows, compacted, left, owed), ingest.Effects{Ended: turnID}, nil
}

func stillOwed(
	ev canonical.Event,
) (
	[]modelledger.Row,
	error,
) {
	listed := ev.Tasks != nil && len(ev.Tasks.Running) > 0
	if !ev.OwesTurn || !listed {
		return nil, nil
	}
	row, err := modelledger.NewRow(ledgerrow.KindTurnOwed, "", "", ledgerturn.Owed{Owed: true})
	return []modelledger.Row{row}, err
}

func leftRunning(
	st modelledger.State,
	turnID string,
	names []string,
) (
	[]modelledger.Row,
	error,
) {
	return ledger.KeepRunning(st, turnID, names)
}

func MapIdle(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	rows, fx, err := mapIdle(st, src)
	paying := ev.PaysTurn && st.TurnOwed()
	if err != nil || !paying {
		return rows, fx, err
	}
	paid, err := modelledger.NewRow(ledgerrow.KindTurnOwed, "", "", ledgerturn.Owed{})
	return append(rows, paid), fx, err
}

func mapIdle(
	st modelledger.State,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	turnID, rows, closes, err := ledger.EndTurnOf(st, src.RunnerID, "", ledgerturn.Ended{
		Status: string(prompt.TurnStatusDone), Reason: ledgerturn.ReasonProviderIdle,
	})
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	if closes {
		return idleClosing(st, turnID, rows, src)
	}
	if _, running := st.RunningTurn(); running || src.Channel == model.ChannelAPI {
		return nil, ingest.Effects{}, nil
	}
	settled, err := ledger.SettleUntaken(st, func(p prompt.Prompt) bool {
		return p.RunnerID == src.RunnerID
	}, src.Command)
	return settled, ingest.Effects{}, err
}

func idleClosing(
	st modelledger.State,
	turnID string,
	ended []modelledger.Row,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	closing, err := closingRows(st, turnID, "", src)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	return append(closing, ended...), ingest.Effects{Ended: turnID}, nil
}

func LastText(
	texts []delta.RowDraftText,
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
	ledgerask.Pending,
) bool {
	return false
}

func answerableOutlives(
	ask ledgerask.Pending,
) bool {
	return ask.Answerable
}

func abandonAsks(
	st modelledger.State,
	turnID string,
	outlives func(ledgerask.Pending) bool,
) (
	rows []modelledger.Row,
	err error,
) {
	for _, ask := range st.PendingAsks() {
		if ask.TurnID != turnID || outlives(ask) {
			continue
		}
		resolved, err := prompt.ResolveAsk(st, ask.AskID, ledgerask.ResolutionAbandoned, nil)
		if err != nil {
			return nil, err
		}
		rows = append(rows, resolved...)
	}
	return rows, nil
}

func Salvage(
	st modelledger.State,
	answers []delta.RowDraftText,
) (
	rows []modelledger.Row,
	err error,
) {
	for _, answer := range answers {
		if answer.TurnID == "" || st.HasChunk(answer.Scope, answer.ID, ledgermessage.IndexComplete) {
			continue
		}
		row, err := modelledger.NewRow(ledgerrow.KindAssistantText, answer.TurnID, answer.Scope,
			ledgermessage.AssistantText{MessageID: answer.ID, Index: ledgermessage.IndexComplete, Text: answer.Text})
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}
