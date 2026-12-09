package schedule

const (
	TimerForgePoll  = "forge-poll"
	TimerPRSweep    = "pr-sweep"
	TimerOriginSync = "origin-sync"
)

func (s *Service) Timer(
	space string,
	id string,
) error {
	switch id {
	case TimerForgePoll:
		return s.pollForge(space)
	case TimerPRSweep:
		return s.sweepPulls(space)
	case TimerOriginSync:
		return s.syncOrigin(space, fetchOnly)
	default:
		return UnknownTimerError{ID: id}
	}
}
