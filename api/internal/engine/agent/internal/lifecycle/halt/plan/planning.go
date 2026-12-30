package plan

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

const stoppedMoveReason = "stopped"

type planning struct {
	cut           func(st ledger.State, diff, kept string) ([]ledger.Row, error)
	liveDiff      func(threadID, runnerID string) string
	cancelPending func(st ledger.State, reason string) ([]ledger.Row, error)
	threadID      string
	runnerID      string
	kept          string
	running       bool
}

func NewPlan(
	liveDiff func(threadID, runnerID string) string,
	cancelPending func(st ledger.State, reason string) ([]ledger.Row, error),
	threadID string,
	runnerID string,
	kept string,
	cut func(st ledger.State, diff, kept string) ([]ledger.Row, error),
) Plan {
	return &planning{
		liveDiff: liveDiff, cancelPending: cancelPending, threadID: threadID, runnerID: runnerID, kept: kept, cut: cut,
	}
}

func (p *planning) Running() bool {
	return p.running
}

func (p *planning) Decide(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	turn, running := st.RunningTurn()
	p.running = running
	rows, err := p.cut(st, p.liveDiff(p.threadID, p.runnerID), p.kept)
	if err != nil {
		return nil, err
	}
	cancelled, err := p.cancelPending(st, stoppedMoveReason)
	rows = append(rows, cancelled...)
	if err != nil || !running {
		return rows, err
	}
	divider, err := ledger.NewRow(ledger.KindMarker, turn.ID, "",
		session.Marker{Kind: session.MarkerStopped})
	return append(rows, divider), err
}

func Stopped(
	st ledger.State,
	diff string,
	kept string,
) (
	[]ledger.Row,
	error,
) {
	return runner.Stop(st, diff, kept, prompt.ReasonStopped)
}
