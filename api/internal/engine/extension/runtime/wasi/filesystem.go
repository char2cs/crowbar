package wasi

import (
	"context"
	"errors"
	"fmt"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
	"github.com/partite-ai/wacogo/wasi/filesystem/preopens"
	filesystem "github.com/partite-ai/wacogo/wasi/filesystem/types"
)

type wasiFilesystem struct {
	types    *host.ComponentInstance
	preopens *host.ComponentInstance
}

func newWasiFilesystem(
	ctx context.Context,
	engine *wacogo.Engine,
	io *wasiIo,
	clock *wasiClock,
) (
	fs *wasiFilesystem,
	err error,
) {
	types, err := filesystem.NewInstance(
		ctx,
		engine,
		io.failure,
		io.poll,
		io.streams,
		clock.wall,
	)
	if err != nil {
		return nil, fmt.Errorf("wasi filesystem: types: %w", err)
	}
	directories, err := preopens.NewInstance(
		ctx,
		engine,
		io.failure,
		io.poll,
		io.streams,
		types,
		clock.wall,
		preopens.EmptyFS{},
	)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("wasi filesystem: preopens: %w", err),
			closeInstances(ctx, types),
		)
	}
	return &wasiFilesystem{types: types, preopens: directories}, nil
}

func (fs *wasiFilesystem) Imports() (imports []wacogo.InstantiateOption) {
	return []wacogo.InstantiateOption{
		wacogo.WithInstanceImport(filesystem.InterfaceName, fs.types.Core()),
		wacogo.WithInstanceImport(preopens.InterfaceName, fs.preopens.Core()),
	}
}

func (fs *wasiFilesystem) Close(ctx context.Context) (err error) {
	return closeInstances(ctx, fs.preopens, fs.types)
}
