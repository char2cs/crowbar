package stop

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func compactionEnd(
	st ledger.State,
	providerTurnID string,
) (
	rows []ledger.Row,
	ended bool,
	err error,
) {
	_, armed := st.Compaction()
	if armed == "" || armed != providerTurnID {
		return nil, false, nil
	}
	row, err := ledger.NewRow(ledger.KindMarker, "", "",
		ledger.Marker{Kind: ledger.MarkerCompactionEnded, ProviderTurnID: providerTurnID})
	return []ledger.Row{row}, true, err
}

func compactionEndedWith(
	st ledger.State,
	turnID string,
) (
	[]ledger.Row,
	error,
) {
	if !st.CompactionIn(turnID) {
		return nil, nil
	}
	row, err := ledger.NewRow(ledger.KindMarker, turnID, "", ledger.Marker{Kind: ledger.MarkerCompactionEnded})
	return []ledger.Row{row}, err
}

func MapCompaction(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
) (
	[]ledger.Row,
	error,
) {
	rows, err := compactionMarker(st, ev, src)
	if err != nil {
		return nil, err
	}
	settled, err := ledger.SettleConsumed(st, func(p ledger.Prompt) bool {
		return p.RunnerID == src.RunnerID && p.Runs(src.CompactCommand)
	}, ledger.ReasonProviderBuiltin)
	return append(rows, settled...), err
}

func compactionMarker(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
) (
	[]ledger.Row,
	error,
) {
	open, _ := st.Compaction()
	detail := ""
	if ev.Interrupt != nil {
		detail = ev.Interrupt.Detail
	}
	starts := ev.Kind == model.HookCompactPre && !open && turn.StartsOn(st, src.RunnerID)
	if starts {
		return compactionStarted(st, ev, src, detail)
	}
	if ev.Kind != model.HookCompactPost || !open {
		return nil, nil
	}
	row, err := ledger.NewRow(ledger.KindMarker, turn.RunningTurn(st), "",
		ledger.Marker{Kind: ledger.MarkerCompactionEnded, Detail: detail})
	return []ledger.Row{row}, err
}

func compactionStarted(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	detail string,
) (
	[]ledger.Row,
	error,
) {
	marker := ledger.Marker{Kind: ledger.MarkerCompactionStarted, Detail: detail}
	if src.Manual && detail == "" {
		marker.Detail = "manual"
	}
	running := turn.RunningTurn(st)
	if running == "" {
		marker.ProviderTurnID = ev.TurnID
	}
	row, err := ledger.NewRow(ledger.KindMarker, running, "", marker)
	return []ledger.Row{row}, err
}
