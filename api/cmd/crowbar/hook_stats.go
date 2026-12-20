package main

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/option"
)

type hookStats interface {
	bind(
		count option.ExpiredLeases,
	)
	bindIdle(
		idle option.BusIdle,
	)
	settled(
		ctx context.Context,
	) (
		int,
		error,
	)
}
