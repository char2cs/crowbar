package conversation

import "slices"

type State string

const (
	Unbound State = "unbound"
	Bound   State = "bound"
	Lost    State = "lost"
)

func (s State) successors() []State {
	switch s {
	case Unbound, Lost:
		return []State{Bound}
	case Bound:
		return []State{Lost, Bound}
	}
	return nil
}

func (s State) Next(to State) (
	State,
	bool,
) {
	if slices.Contains(s.successors(), to) {
		return to, true
	}
	return s, false
}
