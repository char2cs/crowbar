package main

import (
	"context"

	"github.com/char2cs/crowbar/api/internal"
)

type hookStats interface {
	bind(
		count internal.ExpiredLeases,
	)
	bindIdle(
		idle internal.BusIdle,
	)
	settled(
		ctx context.Context,
	) (
		int,
		error,
	)
}
