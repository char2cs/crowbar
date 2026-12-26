//go:build !testhooks

package data

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/option"
)

func bindExpiredLeases(
	_ func(count option.ExpiredLeases),
	_ func(ctx context.Context, now time.Time) (int, error),
	_ option.Clock,
) {
}
