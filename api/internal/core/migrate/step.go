package migrate

import (
	"context"
)

type Step struct {
	Number int
	Name   string
	Phase  Phase
	From   int
	To     int
	Plan   func(ctx context.Context, env Env) (Plan, error)
	Recurs bool
}

func (s Step) ID() ID {
	return ID{Number: s.Number, Name: s.Name}
}

func (s Step) bumps() bool {
	return s.To == s.From+1
}
