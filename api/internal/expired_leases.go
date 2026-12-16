package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

type ExpiredLeases func(ctx context.Context) (int, error)

func bindExpiredLeases(
	bind func(count ExpiredLeases),
	reader operation.Reader,
	clock Clock,
) {
	if bind == nil {
		return
	}
	bind(func(ctx context.Context) (int, error) {
		return reader.CountExpired(ctx, clock.Now())
	})
}
