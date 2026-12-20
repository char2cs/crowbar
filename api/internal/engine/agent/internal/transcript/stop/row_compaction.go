package stop

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func compactionEnd(
	st modelledger.State,
	providerTurnID string,
) (
	rows []modelledger.Row,
	ended bool,
	err error,
) {
	_, armed := st.Compaction()
	if armed == "" || armed != providerTurnID {
		return nil, false, nil
	}
	row, err := modelledger.NewRow(modelledger.KindMarker, "", "",
		session.Marker{Kind: ledger.MarkerCompactionEnded, ProviderTurnID: providerTurnID})
	return []modelledger.Row{row}, true, err
}

func compactionEndedWith(
	st modelledger.State,
	turnID string,
) (
	[]modelledger.Row,
	error,
) {
	if !st.CompactionIn(turnID) {
		return nil, nil
	}
	row, err := modelledger.NewRow(modelledger.KindMarker, turnID, "", session.Marker{Kind: ledger.MarkerCompactionEnded})
	return []modelledger.Row{row}, err
}

func MapCompaction(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
) (
	[]modelledger.Row,
	error,
) {
	rows, err := compactionMarker(st, ev, src)
	if err != nil {
		return nil, err
	}
	settled, err := prompt.SettleConsumed(st, func(p prompt.Prompt) bool {
		return p.RunnerID == src.RunnerID && p.Runs(src.CompactCommand)
	}, prompt.ReasonProviderBuiltin)
	return append(rows, settled...), err
}

func compactionMarker(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
) (
	[]modelledger.Row,
	error,
) {
	open, _ := st.Compaction()
	detail := ""
	if ev.Interrupt != nil {
		detail = ev.Interrupt.Detail
	}
	starts := ev.Kind == canonical.HookCompactPre && !open && turn.StartsOn(st, src.RunnerID)
	if starts {
		return compactionStarted(st, ev, src, detail)
	}
	if ev.Kind != canonical.HookCompactPost || !open {
		return nil, nil
	}
	row, err := modelledger.NewRow(modelledger.KindMarker, turn.RunningTurn(st), "",
		session.Marker{Kind: ledger.MarkerCompactionEnded, Detail: detail})
	return []modelledger.Row{row}, err
}

func compactionStarted(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
	detail string,
) (
	[]modelledger.Row,
	error,
) {
	marker := session.Marker{Kind: session.MarkerCompactionStarted, Detail: detail}
	if src.Manual && detail == "" {
		marker.Detail = "manual"
	}
	running := turn.RunningTurn(st)
	if running == "" {
		marker.ProviderTurnID = ev.TurnID
	}
	row, err := modelledger.NewRow(modelledger.KindMarker, running, "", marker)
	return []modelledger.Row{row}, err
}
