package halt

import (
	"context"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
)

type threadStopping struct {
	end        End
	interrupts runnerdep.StopInterrupts
}

func NewThread(
	end End,
	interrupts runnerdep.StopInterrupts,
) Thread {
	return &threadStopping{end: end, interrupts: interrupts}
}

func (s *threadStopping) Stop(
	ctx context.Context,
	threadID string,
) error {
	return s.end.End(ctx, threadID, s.interrupts)
}
