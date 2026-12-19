package executor

import (
	"context"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type Scripted struct {
	Results map[string]error
	Calls   atomic.Int64
}

func (e *Scripted) Execute(
	_ context.Context,
	job verdict.Job,
) error {
	e.Calls.Add(1)
	return e.Results[string(job.Case.ID)]
}
