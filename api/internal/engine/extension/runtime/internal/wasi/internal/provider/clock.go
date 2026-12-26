package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
	"github.com/partite-ai/wacogo/wasi/clocks/monotonicclock"
	"github.com/partite-ai/wacogo/wasi/clocks/wallclock"
)

type Clock struct {
	wall      *host.ComponentInstance
	monotonic *host.ComponentInstance
}

func NewClock(
	ctx context.Context,
	engine *wacogo.Engine,
	io *IO,
) (
	clock *Clock,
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
	return &Clock{wall: wall, monotonic: monotonic}, nil
}

func (clock *Clock) Imports() (imports []wacogo.InstantiateOption) {
	return []wacogo.InstantiateOption{
		wacogo.WithInstanceImport(monotonicclock.InterfaceName, clock.monotonic.Core()),
	}
}

func (clock *Clock) Close(ctx context.Context) (err error) {
	return closeInstances(ctx, clock.monotonic, clock.wall)
}
