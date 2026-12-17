package main

import (
	"context"

	"github.com/char2cs/crowbar/api/internal"
)

type hookLeases interface {
	bind(
		count internal.ExpiredLeases,
	)
	expired(
		ctx context.Context,
	) (
		int,
		error,
	)
}
