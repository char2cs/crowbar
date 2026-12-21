package plan

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

const stoppedMoveReason = "stopped"

type stopPlanning struct {
	liveDiff      func(threadID, runnerID string) string
	cancelPending func(st ledger.State, reason string) ([]ledger.Row, error)
	threadID      string
	runnerID      string
	kept          string
	running       bool
}

func NewStopPlan(
	liveDiff func(threadID, runnerID string) string,
	cancelPending func(st ledger.State, reason string) ([]ledger.Row, error),
	threadID string,
	runnerID string,
	kept string,
) StopPlan {
	return &stopPlanning{liveDiff: liveDiff, cancelPending: cancelPending, threadID: threadID, runnerID: runnerID, kept: kept}
}

func (p *stopPlanning) Running() bool {
	return p.running
}

func (p *stopPlanning) Decide(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	turn, running := st.RunningTurn()
	p.running = running
	rows, err := runner.Stop(st, p.liveDiff(p.threadID, p.runnerID), p.kept)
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
