package lifecycle

import "slices"

type State string

const (
	StateOff               State = "off"
	StateIdle              State = "idle"
	StateRunning           State = "running"
	StateBackoff           State = "backoff"
	StateCrashed           State = "crashed"
	StateNeedsNewerCrowbar State = "needs-newer-crowbar"
	StateQueueFailed       State = "queue-failed"
)

func (s State) allowedNext() []State {
	switch s {
	case StateOff:
		return []State{StateIdle}
	case StateIdle:
		return []State{StateRunning, StateOff}
	case StateRunning:
		return []State{StateIdle, StateBackoff, StateOff}
	case StateBackoff:
		return []State{StateIdle, StateCrashed, StateOff}
	case StateCrashed:
		return []State{StateIdle, StateOff}
	case StateNeedsNewerCrowbar:
		return []State{StateOff}
	case StateQueueFailed:
	}
	return nil
}

func (s State) CanMove(
	next State,
) bool {
	return slices.Contains(s.allowedNext(), next)
}
