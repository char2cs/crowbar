package wacogo

import (
	"context"
	"errors"
	"fmt"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
	"github.com/partite-ai/wacogo/wasi/clocks/monotonicclock"
	"github.com/partite-ai/wacogo/wasi/clocks/wallclock"
)

type WasiClock struct {
	wall      *host.ComponentInstance
	monotonic *host.ComponentInstance
}

func NewWasiClock(
	ctx context.Context,
	engine *wacogo.Engine,
	io *WasiIo,
) (
	clock *WasiClock,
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
	return &WasiClock{wall: wall, monotonic: monotonic}, nil
}

func (clock *WasiClock) Imports() (imports []wacogo.InstantiateOption) {
	return []wacogo.InstantiateOption{
		wacogo.WithInstanceImport(monotonicclock.InterfaceName, clock.monotonic.Core()),
	}
}

func (clock *WasiClock) Close(ctx context.Context) (err error) {
	return closeInstances(ctx, clock.monotonic, clock.wall)
}
