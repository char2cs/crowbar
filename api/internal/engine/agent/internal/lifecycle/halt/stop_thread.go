package halt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
)

type StopThread interface {
	Stop(
		ctx context.Context,
		threadID string,
	) error
}

type stopThread struct {
	end        StopEnd
	interrupts haltdep.StopInterrupts
}

func NewStopThread(
	end StopEnd,
	interrupts haltdep.StopInterrupts,
) StopThread {
	return &stopThread{end: end, interrupts: interrupts}
}

func (s *stopThread) Stop(
	ctx context.Context,
	threadID string,
) error {
	return s.end.End(ctx, threadID, s.interrupts)
}
