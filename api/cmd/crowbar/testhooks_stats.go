//go:build testhooks

package main

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal"
)

var errLeasesUnbound = errors.New("testhooks: the engine has not opened its operations yet")

type leaseProbe struct {
	count atomic.Pointer[internal.ExpiredLeases]
}

func newHookLeases() hookLeases {
	return &leaseProbe{}
}

func (p *leaseProbe) bind(
	count internal.ExpiredLeases,
) {
	p.count.Store(&count)
}

func (p *leaseProbe) expired(
	ctx context.Context,
) (
	int,
	error,
) {
	count := p.count.Load()
	if count == nil {
		return 0, errLeasesUnbound
	}
	return (*count)(ctx)
}

func leaseOptions(
	leases hookLeases,
) []internal.Option {
	return []internal.Option{internal.WithExpiredLeases(leases.bind)}
}
