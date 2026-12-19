package wasi

import (
	"context"
	"errors"
	"fmt"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
	"github.com/partite-ai/wacogo/wasi/clocks/monotonicclock"
	"github.com/partite-ai/wacogo/wasi/clocks/wallclock"
)

type clockProvider struct {
	wall      *host.ComponentInstance
	monotonic *host.ComponentInstance
}

func newClockProvider(
	ctx context.Context,
	engine *wacogo.Engine,
	io *ioProvider,
) (
	clock *clockProvider,
	err error,
) {
	wall, err := wallclock.NewInstance(ctx, engine)
	if err != nil {
		return nil, fmt.Errorf("wasi clock: wall-clock: %w", err)
	}
	monotonic, err := monotonicclock.NewInstance(ctx, engine, io.poll)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("wasi clock: monotonic-clock: %w", err),
			closeInstances(ctx, wall),
		)
	}
	return &clockProvider{wall: wall, monotonic: monotonic}, nil
}

func (clock *clockProvider) Imports() (imports []wacogo.InstantiateOption) {
	return []wacogo.InstantiateOption{
		wacogo.WithInstanceImport(monotonicclock.InterfaceName, clock.monotonic.Core()),
	}
}

func (clock *clockProvider) Close(ctx context.Context) (err error) {
	return closeInstances(ctx, clock.monotonic, clock.wall)
}
