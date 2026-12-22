package process

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
)

type Probe interface {
	Rows() []limit.Row
	Measure(
		ctx context.Context,
	) (
		[]limit.Verdict,
		error,
	)
}

type probe struct {
	config limit.Config
	root   string
}

func NewProbe(
	config limit.Config,
	root string,
) Probe {
	return &probe{config: config, root: root}
}

func (p *probe) Rows() []limit.Row {
	return []limit.Row{limit.ColdStart(), limit.IdleExtensions()}
}

func (p *probe) Measure(
	ctx context.Context,
) (
	verdicts []limit.Verdict,
	err error,
) {
	starts, startErr := p.coldStarts(ctx)
	idle, idleErr := p.idle(ctx)
	verdicts = []limit.Verdict{limit.Timed(limit.ColdStart(), starts, startErr), idle}
	return verdicts, errors.Join(startErr, idleErr)
}
