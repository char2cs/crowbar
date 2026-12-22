package threadcorpus

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

var (
	ErrMoveRefused      = errors.New("threads refused the move")
	ErrLedgerUnreadable = errors.New("ledger unreadable")
)

type RecordedMoves struct {
	Moves  map[domainthread.ID]string
	Calls  []string
	FailAt domainthread.ID
	failed bool
}

func (r *RecordedMoves) Move(
	_ context.Context,
	moved domainthread.ID,
	folder string,
) error {
	if r.FailAt == moved && !r.failed {
		r.failed = true
		return ErrMoveRefused
	}
	r.Calls = append(r.Calls, moved.String())
	r.Moves[moved] = folder
	return nil
}

func NewRecordedMoves() *RecordedMoves {
	return &RecordedMoves{Moves: map[thread.ID]string{}}
}
