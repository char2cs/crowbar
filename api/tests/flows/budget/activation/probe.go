package activation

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
	return []limit.Row{limit.ColdActivation(), limit.SlotFooter(), limit.InstallCompile()}
}

func (p *probe) Measure(
	ctx context.Context,
) (
	verdicts []limit.Verdict,
	err error,
) {
	cold, slot, footerErr := p.footer(ctx)
	compile, installErr := p.install(ctx)
	verdicts = []limit.Verdict{
		limit.Timed(limit.ColdActivation(), cold, footerErr),
		limit.Timed(limit.SlotFooter(), slot, footerErr),
		limit.Timed(limit.InstallCompile(), compile, installErr),
	}
	return verdicts, errors.Join(footerErr, installErr)
}
