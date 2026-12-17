package migrate

import (
	"context"
	"fmt"
)

const (
	PreOpen Phase = iota + 1
	PostOpen
)

func (p Phase) String() string {
	switch p {
	case PreOpen:
		return "pre-open"
	case PostOpen:
		return "post-open"
	default:
		return fmt.Sprintf("phase(%d)", uint8(p))
	}
}

func (m Marks) Done(
	key string,
) bool {
	_, ok := m[key]
	return ok
}

func (c Counts) Add(
	o Counts,
) {
	for label, n := range o {
		c[label] += n
	}
}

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
