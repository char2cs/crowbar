package halt

import (
	"context"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
)

type stopThreadStopping struct {
	end        StopEnd
	interrupts runnerdep.StopInterrupts
}

func NewStopThread(
	end StopEnd,
	interrupts runnerdep.StopInterrupts,
) StopThread {
	return &stopThreadStopping{end: end, interrupts: interrupts}
}

func (s *stopThreadStopping) Stop(
	ctx context.Context,
	threadID string,
) error {
	return s.end.End(ctx, threadID, s.interrupts)
}
