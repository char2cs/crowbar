package wait

import "slices"

type State struct {
	Waiting bool

	Kind string

	Answers []Answer
}

func (s State) Equal(o State) bool {
	return s.Waiting == o.Waiting && s.Kind == o.Kind && slices.Equal(s.Answers, o.Answers)
}

const Trust = "workspace_trust"
