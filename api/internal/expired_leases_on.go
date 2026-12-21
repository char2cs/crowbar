//go:build testhooks

package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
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
	counter operation.ExpiredCounter,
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
