package halt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
)

type StopThread struct {
	end        *StopEnd
	interrupts haltdep.StopInterrupts
}

func NewStopThread(
	end *StopEnd,
	interrupts haltdep.StopInterrupts,
) *StopThread {
	return &StopThread{end: end, interrupts: interrupts}
}

func (s *StopThread) Stop(
	ctx context.Context,
	threadID string,
) error {
	return s.end.End(ctx, threadID, s.interrupts)
}
