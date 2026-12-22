package incoming

import (
	"context"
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
