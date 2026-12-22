package incoming

import (
	"context"
)

type Incoming interface {
	Request(
		request UninstallRequest,
	) error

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

	Sweep() error

	Watch(
		ctx context.Context,
	) (
		changes <-chan struct{},
		err error,
	)
}
