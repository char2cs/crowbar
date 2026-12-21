//go:build testhooks

package stats

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/option"
)

var errStatsUnbound = errors.New("testhooks: the engine has not opened its operations and bus yet")

type probe struct {
	count atomic.Pointer[option.ExpiredLeases]
	wait  atomic.Pointer[option.BusIdle]
}

func New() Reader {
	return &probe{}
}

func (p *probe) Bind(
	count option.ExpiredLeases,
) {
	p.count.Store(&count)
}

func (p *probe) BindIdle(
	idle option.BusIdle,
) {
	p.wait.Store(&idle)
}

func (p *probe) idle(
	ctx context.Context,
) error {
	wait := p.wait.Load()
	if wait == nil {
		return errStatsUnbound
	}
	return (*wait)(ctx)
}

func (p *probe) expired(
	ctx context.Context,
) (
	int,
	error,
) {
	count := p.count.Load()
	if count == nil {
		return 0, errStatsUnbound
	}
	return (*count)(ctx)
}

func (p *probe) Settled(
	ctx context.Context,
) (
	int,
	error,
) {
	if err := p.idle(ctx); err != nil {
		return 0, err
	}
	return p.expired(ctx)
}
