package double

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

var ErrBoom = errors.New("boom")

type ScriptedExecutor struct {
	Results map[string]error
	Calls   atomic.Int64
}

func (e *ScriptedExecutor) Execute(
	_ context.Context,
	job verdict.Job,
) error {
	e.Calls.Add(1)
	return e.Results[string(job.Case.ID)]
}
