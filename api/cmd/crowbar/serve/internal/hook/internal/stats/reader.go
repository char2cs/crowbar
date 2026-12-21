//go:build testhooks

package stats

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/option"
)

type Reader interface {
	Bind(
		count option.ExpiredLeases,
	)
	BindIdle(
		idle option.BusIdle,
	)
	Settled(
		ctx context.Context,
	) (
		int,
		error,
	)
}
