package operation

import "slices"

type State string

const (
	Accepted  State = "accepted"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Lapsed    State = "lapsed"
	Cancelled State = "cancelled"
)

func OpenStates() []State {
	return []State{Accepted, Running}
}

func (s State) Open() bool {
	return slices.Contains(OpenStates(), s)
}

func (s State) Retryable() bool {
	return s == Failed || s == Lapsed
}
