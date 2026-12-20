//go:build testhooks

package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/option"
)

func bindExpiredLeases(
	bind func(count option.ExpiredLeases),
	reader operation.Reader,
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
		return reader.CountExpired(ctx, clock.Now())
	})
}
