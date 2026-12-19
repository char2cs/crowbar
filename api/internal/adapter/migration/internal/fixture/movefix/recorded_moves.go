package movefix

import (
	"context"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type recordedMoves struct {
	Moves  map[domainthread.ID]string
	Calls  []string
	FailAt domainthread.ID
	failed bool
}

func (r *recordedMoves) Move(
	_ context.Context,
	thread domainthread.ID,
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
