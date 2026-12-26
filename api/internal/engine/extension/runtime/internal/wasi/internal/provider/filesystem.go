package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
	"github.com/partite-ai/wacogo/wasi/filesystem/preopens"
	filesystem "github.com/partite-ai/wacogo/wasi/filesystem/types"
)

type Filesystem struct {
	types    *host.ComponentInstance
	preopens *host.ComponentInstance
}

func NewFilesystem(
	ctx context.Context,
	engine *wacogo.Engine,
	io *IO,
	clock *Clock,
) (
	fs *Filesystem,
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
	return &Filesystem{types: types, preopens: directories}, nil
}

func (fs *Filesystem) Imports() (imports []wacogo.InstantiateOption) {
	return []wacogo.InstantiateOption{
		wacogo.WithInstanceImport(filesystem.InterfaceName, fs.types.Core()),
		wacogo.WithInstanceImport(preopens.InterfaceName, fs.preopens.Core()),
	}
}

func (fs *Filesystem) Close(ctx context.Context) (err error) {
	return closeInstances(ctx, fs.preopens, fs.types)
}
