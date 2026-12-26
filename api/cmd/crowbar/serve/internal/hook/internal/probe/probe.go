//go:build testhooks

package probe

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
	rest  atomic.Pointer[option.BusIdle]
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
	rest option.BusIdle,
) {
	p.wait.Store(&idle)
	p.rest.Store(&rest)
}

func (p *probe) Rest(
	ctx context.Context,
) error {
	return await(ctx, p.rest.Load())
}

func await(
	ctx context.Context,
	idle *option.BusIdle,
) error {
	if idle == nil {
		return errStatsUnbound
	}
	return (*idle)(ctx)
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
	if err := await(ctx, p.wait.Load()); err != nil {
		return 0, err
	}
	return p.expired(ctx)
}
