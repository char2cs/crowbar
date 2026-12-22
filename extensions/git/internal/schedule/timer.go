package schedule

const (
	TimerForgePoll  = "forge-poll"
	TimerPRSweep    = "pr-sweep"
	TimerOriginSync = "origin-sync"
)

func (s *scheduleService) Timer(
	space string,
	id string,
) error {
	switch id {
	case TimerForgePoll:
		return s.pulls.PollForge(space)
	case TimerPRSweep:
		return s.pulls.SweepPulls(space)
	case TimerOriginSync:
		return s.origin.FetchOrigin(space)
	default:
		return UnknownTimerError{ID: id}
	}
}
