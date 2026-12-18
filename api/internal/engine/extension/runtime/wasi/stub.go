package wasi

import (
	"context"
	"errors"
	"io"

	"github.com/partite-ai/wacogo"
)

type Stub interface {
	Imports() (imports []wacogo.InstantiateOption)
	Close(ctx context.Context) (err error)
}

type stack struct {
	io         *ioProvider
	clock      *clockProvider
	filesystem *filesystemProvider
	cli        *cliProvider
}

func New(
	ctx context.Context,
	engine *wacogo.Engine,
	log io.Writer,
) (
	stub Stub,
	err error,
) {
	built := &stack{}
	if err = built.open(ctx, engine, log); err != nil {
		return nil, errors.Join(err, built.Close(ctx))
	}
	return built, nil
}

func (stub *stack) open(
	ctx context.Context,
	engine *wacogo.Engine,
	log io.Writer,
) (
	err error,
) {
	if stub.io, err = newIoProvider(ctx, engine); err != nil {
		return err
	}
	if stub.clock, err = newClockProvider(ctx, engine, stub.io); err != nil {
		return err
	}
	if stub.filesystem, err = newFilesystemProvider(ctx, engine, stub.io, stub.clock); err != nil {
		return err
	}
	stub.cli, err = newCliProvider(ctx, engine, stub.io, log, log)
	return err
}

func (stub *stack) Imports() (imports []wacogo.InstantiateOption) {
	imports = append(imports, stub.io.Imports()...)
	imports = append(imports, stub.clock.Imports()...)
	imports = append(imports, stub.filesystem.Imports()...)
	return append(imports, stub.cli.Imports()...)
}

func (stub *stack) Close(ctx context.Context) (err error) {
	if stub.cli != nil {
		err = errors.Join(err, stub.cli.Close(ctx))
	}
	if stub.filesystem != nil {
		err = errors.Join(err, stub.filesystem.Close(ctx))
	}
	if stub.clock != nil {
		err = errors.Join(err, stub.clock.Close(ctx))
	}
	if stub.io != nil {
		err = errors.Join(err, stub.io.Close(ctx))
	}
	return err
}
