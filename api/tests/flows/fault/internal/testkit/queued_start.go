package testkit

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type QueuedStart struct {
	Engines []*FakeEngine
	Err     error
	Starts  int
}

func (q *QueuedStart) Start(
	_ context.Context,
	_ engine.Spec,
) (
	boot.Engine,
	error,
) {
	if q.Err != nil {
		return nil, q.Err
	}
	next := q.Engines[q.Starts]
	q.Starts++
	return next, nil
}
