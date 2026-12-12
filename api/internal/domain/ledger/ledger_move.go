package ledger

import (
	"errors"
	"fmt"
	"slices"
)

const KindMove Kind = "move"

const (
	MoveRequested = "requested"
	MoveApplying  = "applying"
	MoveDone      = "done"
	MoveFailed    = "failed"
	MoveCancelled = "cancelled"
)

var ErrMoveWaits = errors.New("ledger: move waits for its parent thread")

func isMovePhase(phase string) bool {
	return slices.Contains([]string{MoveRequested, MoveApplying, MoveDone, MoveFailed, MoveCancelled}, phase)
}

func checkMove(r Row) error {
	return checkNamed(r, func(b Move) bool {
		targeted := !isMoveOpen(b.Phase) || b.To != ""
		return b.RequestID != "" && isMovePhase(b.Phase) && targeted
	})
}

func isMoveOpen(phase string) bool {
	return phase == MoveRequested || phase == MoveApplying
}

func (s *State) applyMove(r Row) {
	body, err := DecodeBody[Move](r)
	if err != nil {
		return
	}
	if isMoveOpen(body.Phase) {
		s.moves.pending = &body
		s.moves.failed = nil
		return
	}
	if s.moves.pending != nil && s.moves.pending.RequestID == body.RequestID {
		s.moves.pending = nil
	}
	if body.Phase == MoveFailed {
		s.moves.failed = &body
	}
	if body.Phase != MoveDone {
		return
	}
	s.moves.here = body.ToDir
	s.moves.left = slices.DeleteFunc(s.moves.left, func(d string) bool { return d == body.ToDir })
	leftBehind := body.FromDir != "" && body.FromDir != body.ToDir
	if leftBehind && !slices.Contains(s.moves.left, body.FromDir) {
		s.moves.left = append(s.moves.left, body.FromDir)
	}
	if s.moves.owed == nil {
		s.moves.fromDir = body.FromDir
	}
	s.moves.owed = &body
}

func (s *State) noteDelivered(requestID string) {
	if requestID != "" {
		s.moves.owed = nil
	}
}

func (s State) PendingMove() (
	Move,
	bool,
) {
	if s.moves.pending == nil {
		return Move{}, false
	}
	return *s.moves.pending, true
}

func (s State) FailedMove() (
	Move,
	bool,
) {
	if s.moves.failed == nil {
		return Move{}, false
	}
	return *s.moves.failed, true
}

func (s State) MoveReady() (
	Move,
	bool,
) {
	m, ok := s.PendingMove()
	idle := !s.Busy() && len(s.pending) == 0
	if !ok || !idle {
		return Move{}, false
	}
	return m, true
}

func (s State) LeftDirs() []string { return slices.Clone(s.moves.left) }

func (s State) MovedTo() string { return s.moves.here }

func (s State) MoveNote() string {
	m := s.moves.owed
	if m == nil {
		return ""
	}
	note := ""
	if m.Note != "" {
		note = " " + m.Note
	}
	return fmt.Sprintf("<system-reminder>Crowbar moved this conversation to another folder. You now work in %s. "+
		"Run every command and write every file there. The folder you used before, %s, is no longer yours: "+
		"do not write to it. Uncommitted edits you made there were not brought over; do not re-apply them "+
		"unless the user asks.%s</system-reminder>\n\n", m.ToDir, s.moves.fromDir, note)
}

func (m moves) clone() moves {
	m.left = slices.Clone(m.left)
	return m
}
