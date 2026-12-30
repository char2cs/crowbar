package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

type Summary struct {
	LiveRunnerID string
	LastTurn     *turn.Turn
	Reply        string
	PendingMove  *move.Move
	MoveFailed   string
	Asking       bool
}

func (s State) Summary() (summary Summary) {
	live, _ := s.LiveRunner()
	failed, _ := s.FailedMove()
	summary = Summary{LiveRunnerID: live.RunnerID, MoveFailed: failed.Reason, Asking: len(s.OpenAsks()) > 0}
	if last, found := s.LastTurn(); found {
		summary.LastTurn = &last
		_, summary.Reply, _ = s.Reply(last.ID)
	}
	if pending, moving := s.PendingMove(); moving {
		summary.PendingMove = &pending
	}
	return summary
}
