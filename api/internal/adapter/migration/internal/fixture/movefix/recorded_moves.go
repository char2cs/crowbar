package movefix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type recordedMoves struct {
	Moves  map[domain.ThreadID]string
	Calls  []string
	FailAt domain.ThreadID
	failed bool
}

func (r *recordedMoves) Move(
	_ context.Context,
	thread domain.ThreadID,
	folder string,
) error {
	if r.FailAt == thread && !r.failed {
		r.failed = true
		return ErrMoveRefused
	}
	r.Calls = append(r.Calls, thread.String())
	r.Moves[thread] = folder
	return nil
}
