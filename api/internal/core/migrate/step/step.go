package step

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
)

type Step struct {
	Number int
	Name   string
	Phase  Phase
	From   int
	To     int
	Plan   func(ctx context.Context, env Env) (change.Plan, error)
	Recurs bool
}

func (s Step) ID() ID {
	return ID{Number: s.Number, Name: s.Name}
}

func (s Step) Bumps() bool {
	return s.To == s.From+1
}
