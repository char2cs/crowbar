package halt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
)

const stoppedMoveReason = "stopped"

type StopPlan struct {
	turns    haltdep.StopTurns
	moves    haltdep.StopMoves
	threadID string
	RunnerID string
	kept     string
	running  bool
}

func NewStopPlan(
	turns haltdep.StopTurns,
	moves haltdep.StopMoves,
	threadID string,
	runnerID string,
	kept string,
) *StopPlan {
	return &StopPlan{turns: turns, moves: moves, threadID: threadID, RunnerID: runnerID, kept: kept}
}

func (p *StopPlan) Running() bool {
	return p.running
}

func (p *StopPlan) Decide(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	turn, running := st.RunningTurn()
	p.running = running
	rows, err := ledger.Stop(st, p.turns.LiveDiff(p.threadID, p.RunnerID), p.kept)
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
