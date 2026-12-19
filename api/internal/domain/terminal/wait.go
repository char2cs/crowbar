package terminal

import "slices"

type Wait struct {
	Waiting bool

	Kind string

	Answers []Answer
}

func (w Wait) Equal(o Wait) bool {
	return w.Waiting == o.Waiting && w.Kind == o.Kind && slices.Equal(w.Answers, o.Answers)
}

const (
	WaitTrust = "workspace_trust"
)
