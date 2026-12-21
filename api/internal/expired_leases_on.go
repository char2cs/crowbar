//go:build testhooks

package internal

import (
	"context"
)

func WithExpiredLeases(
	bind func(count ExpiredLeases),
) Option {
	return func(o *rootOpts) {
		o.bindLeases = bind
	}
}

func bindExpiredLeases(
	bind func(count ExpiredLeases),
	counter expiredCounter,
	clock Clock,
) {
	if bind == nil {
		return
	}
	bind(func(
		ctx context.Context,
	) (
		int,
		error,
	) {
		return counter.CountExpired(ctx, clock.Now())
	})
}
