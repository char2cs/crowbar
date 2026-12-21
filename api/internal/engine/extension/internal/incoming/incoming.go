package incoming

import (
	"context"
	"log/slog"
)

type Incoming struct {
	Requesting interface {
		Request(
			request UninstallRequest,
		) error
	}
	Sweeping interface {
		Files() (
			paths []string,
			err error,
		)

		Discard(
			path string,
		) error

		Quarantine(
			path string,
		) error
	}
	Watching interface {
		Watch(
			ctx context.Context,
		) (
			changes <-chan struct{},
			err error,
		)
	}
}

func New(
	home string,
	logger *slog.Logger,
) Incoming {
	held := newSpool(home, logger)
	return Incoming{Requesting: held, Sweeping: held, Watching: held}
}
