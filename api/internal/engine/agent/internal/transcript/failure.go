package transcript

import (
	"cmp"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

func mapFailure(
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
	fail, reply := turnFailure(ev)
	failed, _, fresh, err := ledger.FailTurnOf(st, src.RunnerID, ev.TurnID, fail)
	if err != nil {
		return nil, RowEffects{}, err
	}
	if fresh {
		settled, err := ledger.SettleCarried(st, src.RunnerID, ledger.ReasonTurnFailed)
		return append([]ledger.Row{failed}, settled...), RowEffects{}, err
	}
	rows, err := closingRows(st, failed.TurnID, reply, src)
	if err != nil {
		return nil, RowEffects{}, err
	}
	rows = append(rows, failed)
	compacted, err := compactionEndedWith(st, failed.TurnID)
	if err != nil {
		return nil, RowEffects{}, err
	}
	return append(rows, compacted...), RowEffects{Ended: failed.TurnID}, nil
}

func turnFailure(
	ev canonical.Event,
) (
	fail ledger.TurnFailed,
	reply string,
) {
	fail = ledger.TurnFailed{Reason: ledger.ReasonTurnFailed, Detail: ev.Message}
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

func noticeRows(
	st ledger.State,
	runnerID string,
	notice terminal.Notice,
	live RowUnrecorded,
) (
	[]ledger.Row,
	error,
) {
	fail := ledger.TurnFailed{Reason: notice.Kind, Detail: notice.Text}
	if notice.Kind == terminal.NoticeUsageLimit {
		fail.Kind = hook.FailureLimit
	}
	if _, running := st.RunningTurn(); !running {
		return idleNoticeRows(st, runnerID, notice, fail)
	}
	failed, closes, _, err := ledger.FailTurnOf(st, runnerID, "", fail)
	if err != nil || !closes {
		return nil, err
	}
	rows, err := closingRows(st, failed.TurnID, "", RowSource{Live: live})
	if err != nil {
		return nil, err
	}
	return append(rows, failed), nil
}

func idleNoticeRows(
	st ledger.State,
	runnerID string,
	notice terminal.Notice,
	fail ledger.TurnFailed,
) (
	[]ledger.Row,
	error,
) {
	failed, _, _, err := ledger.FailTurnOf(st, runnerID, uuid.NewString(), fail)
	if err != nil {
		return nil, err
	}
	settled, err := ledger.SettleCarried(st, runnerID, notice.Kind)
	return append([]ledger.Row{failed}, settled...), err
}
