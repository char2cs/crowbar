//go:build testhooks

package data

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/option"
)

func bindExpiredLeases(
	bind func(count option.ExpiredLeases),
	countExpired func(ctx context.Context, now time.Time) (int, error),
	clock option.Clock,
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
		return countExpired(ctx, clock.Now())
	})
}
