package lifecycle

import "context"

type StopThread struct {
	end        *StopEnd
	interrupts StopInterrupts
}

func NewStopThread(
	end *StopEnd,
	interrupts StopInterrupts,
) *StopThread {
	return &StopThread{end: end, interrupts: interrupts}
}

func (s *StopThread) Stop(
	ctx context.Context,
	threadID string,
) error {
	return s.end.End(ctx, threadID, s.interrupts)
}
