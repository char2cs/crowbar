package stop

import (
	"cmp"
	"slices"

	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
)

func MapFailure(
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
	fail, reply := turnFailure(ev)
	failed, _, fresh, err := ledger.FailTurnOf(st, src.RunnerID, ev.TurnID, fail)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	if fresh {
		settled, err := ledger.SettleCarried(st, src.RunnerID, ledgerturn.ReasonTurnFailed)
		return append([]modelledger.Row{failed}, settled...), ingest.Effects{}, err
	}
	rows, err := closingRows(st, failed.TurnID, reply, src)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	rows = append(rows, failed)
	compacted, err := compactionEndedWith(st, failed.TurnID)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	left, err := leftRunning(st, failed.TurnID, ev.LeavesRunning)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	return slices.Concat(rows, compacted, left), ingest.Effects{Ended: failed.TurnID}, nil
}

func turnFailure(
	ev canonical.Event,
) (
	fail session.TurnFailed,
	reply string,
) {
	fail = session.TurnFailed{Reason: ledgerturn.ReasonTurnFailed, Detail: ev.Message}
	if ev.Failure == nil {
		return fail, ""
	}
	fail.Reason = cmp.Or(ev.Failure.Reason, fail.Reason)
	fail.Detail = cmp.Or(ev.Failure.Detail, ev.Message)
	fail.Kind = ev.Failure.Kind
	if ev.Failure.Detail != "" {
		reply = ev.Message
	}
	return fail, reply
}

func NoticeRows(
	st modelledger.State,
	runnerID string,
	notice provider.TerminalNotice,
	live ingest.Unrecorded,
) (
	[]modelledger.Row,
	error,
) {
	fail := session.TurnFailed{Reason: notice.Kind, Detail: notice.Text}
	if notice.Kind == provider.TerminalNoticeUsageLimit {
		fail.Kind = canonical.FailureLimit
	}
	if _, running := st.RunningTurn(); !running {
		return idleNoticeRows(st, runnerID, notice, fail)
	}
	failed, closes, _, err := ledger.FailTurnOf(st, runnerID, "", fail)
	if err != nil || !closes {
		return nil, err
	}
	rows, err := closingRows(st, failed.TurnID, "", ingest.Source{Live: live})
	if err != nil {
		return nil, err
	}
	return append(rows, failed), nil
}

func idleNoticeRows(
	st modelledger.State,
	runnerID string,
	notice provider.TerminalNotice,
	fail session.TurnFailed,
) (
	[]modelledger.Row,
	error,
) {
	failed, _, _, err := ledger.FailTurnOf(st, runnerID, uuid.NewString(), fail)
	if err != nil {
		return nil, err
	}
	settled, err := ledger.SettleCarried(st, runnerID, notice.Kind)
	return append([]modelledger.Row{failed}, settled...), err
}
