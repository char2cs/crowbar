package wacogo

import (
	"context"
	"errors"
	"io"

	"github.com/partite-ai/wacogo"
)

type instanceStub struct {
	io         *WasiIo
	clock      *WasiClock
	filesystem *WasiFilesystem
	cli        *WasiCli
}

func newInstanceStub(
	ctx context.Context,
	engine *wacogo.Engine,
	log io.Writer,
) (
	stub *instanceStub,
	err error,
) {
	stub = &instanceStub{}
	if err = stub.open(ctx, engine, log); err != nil {
		return nil, errors.Join(err, stub.Close(ctx))
	}
	return stub, nil
}

func (stub *instanceStub) open(
	ctx context.Context,
	engine *wacogo.Engine,
	log io.Writer,
) (
	err error,
) {
	if stub.io, err = NewWasiIo(ctx, engine); err != nil {
		return err
	}
	if stub.clock, err = NewWasiClock(ctx, engine, stub.io); err != nil {
		return err
	}
	if stub.filesystem, err = NewWasiFilesystem(ctx, engine, stub.io, stub.clock); err != nil {
		return err
	}
	stub.cli, err = NewWasiCli(ctx, engine, stub.io, log, log)
	return err
}

func (stub *instanceStub) Imports() (imports []wacogo.InstantiateOption) {
	imports = append(imports, stub.io.Imports()...)
	imports = append(imports, stub.clock.Imports()...)
	imports = append(imports, stub.filesystem.Imports()...)
	return append(imports, stub.cli.Imports()...)
}

func (stub *instanceStub) Close(ctx context.Context) (err error) {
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
