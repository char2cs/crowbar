package plan

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

const stoppedMoveReason = "stopped"

type planning struct {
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
) Plan {
	return &planning{liveDiff: liveDiff, cancelPending: cancelPending, threadID: threadID, runnerID: runnerID, kept: kept}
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
	rows, err := runner.Stop(st, p.liveDiff(p.threadID, p.runnerID), p.kept, prompt.ReasonStopped)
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
