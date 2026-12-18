//go:build testhooks

package main

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal"
)

var errStatsUnbound = errors.New("testhooks: the engine has not opened its operations and bus yet")

type statsProbe struct {
	count atomic.Pointer[internal.ExpiredLeases]
	wait  atomic.Pointer[internal.BusIdle]
}

func newHookStats() hookStats {
	return &statsProbe{}
}

func (p *statsProbe) bind(
	count internal.ExpiredLeases,
) {
	p.count.Store(&count)
}

func (p *statsProbe) bindIdle(
	idle internal.BusIdle,
) {
	p.wait.Store(&idle)
}

func (p *statsProbe) idle(
	ctx context.Context,
) error {
	wait := p.wait.Load()
	if wait == nil {
		return errStatsUnbound
	}
	return (*wait)(ctx)
}

func (p *statsProbe) expired(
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

func (p *statsProbe) settled(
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

func statsOptions(
	stats hookStats,
) []internal.Option {
	return []internal.Option{internal.WithExpiredLeases(stats.bind), internal.WithBusIdle(stats.bindIdle)}
}
