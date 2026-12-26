package loader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/host"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wasi"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	compileFailure    = "compile component: %w"
	loaderBindFailure = "bind world: %w"
	compileAction     = "compile"
)

type bound struct {
	engine   *wacogo.Engine
	bindings *wit.Bindings
	log      io.Writer
	building chan struct{}
}

func New(
	ctx context.Context,
	engine *wacogo.Engine,
	log io.Writer,
) (
	linker Linker,
	compile func(ctx context.Context, wasm []byte) (Module, error),
	err error,
) {
	bindings, err := wit.NewBindings(ctx, engine)
	if err != nil {
		return nil, nil, fmt.Errorf(loaderBindFailure, err)
	}
	built := &bound{engine: engine, bindings: bindings, log: log, building: make(chan struct{}, 1)}
	return built, built.Compile, nil
}

func (loader *bound) Close(ctx context.Context) (err error) {
	return loader.bindings.Close(ctx)
}

func (loader *bound) Compile(
	ctx context.Context,
	wasm []byte,
) (
	module Module,
	err error,
) {
	var component *wacogo.Component
	err = crash.Guard(compileAction, func() (loadErr error) {
		component, loadErr = loader.engine.LoadComponent(ctx, bytes.NewReader(wasm))
		return loadErr
	})
	if err != nil {
		return nil, fmt.Errorf(compileFailure, err)
	}
	if err = check.Imports(component.Imports()); err != nil {
		return nil, fmt.Errorf(compileFailure, joinClose(ctx, err, component))
	}
	return &compiled{component: component}, nil
}

func (loader *bound) Caller(ctx context.Context) (
	caller *host.ComponentInstance,
	err error,
) {
	return loader.bindings.Caller(ctx, dispatch.WallClock())
}

func (loader *bound) Open(
	ctx context.Context,
) (
	hosts Hosts,
	err error,
) {
	select {
	case loader.building <- struct{}{}:
		defer func() { <-loader.building }()
	case <-ctx.Done():
		return nil, fmt.Errorf(loaderBindFailure, context.Cause(ctx))
	}
	stub, err := wasi.New(ctx, loader.engine, loader.log)
	if err != nil {
		return nil, fmt.Errorf(loaderBindFailure, err)
	}
	linked, err := loader.bindings.Link(ctx, dispatch.Imports())
	if err != nil {
		return nil, errors.Join(fmt.Errorf(loaderBindFailure, err), stub.Close(ctx))
	}
	return &linkedHosts{stub: stub, linked: linked}, nil
}
