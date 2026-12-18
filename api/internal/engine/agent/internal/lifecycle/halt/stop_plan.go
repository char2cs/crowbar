package halt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
)

const stoppedMoveReason = "stopped"

type StopPlan interface {
	Running() bool

	Decide(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	)
}

type stopPlan struct {
	turns    haltdep.StopTurns
	moves    haltdep.StopMoves
	threadID string
	runnerID string
	kept     string
	running  bool
}

func NewStopPlan(
	turns haltdep.StopTurns,
	moves haltdep.StopMoves,
	threadID string,
	runnerID string,
	kept string,
) StopPlan {
	return &stopPlan{turns: turns, moves: moves, threadID: threadID, runnerID: runnerID, kept: kept}
}

func (p *stopPlan) Running() bool {
	return p.running
}

func (p *stopPlan) Decide(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	turn, running := st.RunningTurn()
	p.running = running
	rows, err := ledger.Stop(st, p.turns.LiveDiff(p.threadID, p.runnerID), p.kept)
	if err != nil {
		return nil, err
	}
	cancelled, err := p.moves.CancelPending(st, stoppedMoveReason)
	rows = append(rows, cancelled...)
	if err != nil || !running {
		return rows, err
	}
	divider, err := ledger.NewRow(ledger.KindMarker, turn.ID, "",
		ledger.Marker{Kind: ledger.MarkerStopped})
	return append(rows, divider), err
}
