package wasi

import (
	"context"
	"errors"
	"fmt"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"
	"github.com/partite-ai/wacogo/wasi/io/poll"
	"github.com/partite-ai/wacogo/wasi/io/streams"
	"github.com/partite-ai/wacogo/wasi/io/wioerror"
)

type ioProvider struct {
	failure *host.ComponentInstance
	poll    *host.ComponentInstance
	streams *host.ComponentInstance
}

func newIoProvider(
	ctx context.Context,
	engine *wacogo.Engine,
) (
	io *ioProvider,
	err error,
) {
	failure, err := wioerror.NewInstance(ctx, engine)
	if err != nil {
		return nil, fmt.Errorf("wasi io: error: %w", err)
	}
	pollable, err := poll.NewInstance(ctx, engine)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("wasi io: poll: %w", err),
			closeInstances(ctx, failure),
		)
	}
	stream, err := streams.NewInstance(ctx, engine, failure, pollable)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("wasi io: streams: %w", err),
			closeInstances(ctx, pollable, failure),
		)
	}
	return &ioProvider{failure: failure, poll: pollable, streams: stream}, nil
}

func (io *ioProvider) Imports() (imports []wacogo.InstantiateOption) {
	return []wacogo.InstantiateOption{
		wacogo.WithInstanceImport(wioerror.InterfaceName, io.failure.Core()),
		wacogo.WithInstanceImport(poll.InterfaceName, io.poll.Core()),
		wacogo.WithInstanceImport(streams.InterfaceName, io.streams.Core()),
	}
}

func (io *ioProvider) Close(ctx context.Context) (err error) {
	return closeInstances(ctx, io.streams, io.poll, io.failure)
}

func closeInstances(
	ctx context.Context,
	instances ...*host.ComponentInstance,
) (err error) {
	for _, instance := range instances {
		err = errors.Join(err, instance.Close(ctx))
	}
	return err
}
