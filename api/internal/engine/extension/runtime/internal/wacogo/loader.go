package wacogo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/partite-ai/wacogo"
)

const (
	compileFailure    = "compile component: %w"
	loaderBindFailure = "bind world: %w"
	compileAction     = "compile"
)

type Loader struct {
	engine   *wacogo.Engine
	bindings *Bindings
	stub     *instanceStub
	linked   *Linked
}

func NewLoader(
	ctx context.Context,
	engine *wacogo.Engine,
	log io.Writer,
) (
	loader *Loader,
	err error,
) {
	bindings, err := NewBindings(ctx, engine)
	if err != nil {
		return nil, fmt.Errorf(loaderBindFailure, err)
	}
	stub, err := newInstanceStub(ctx, engine, log)
	if err != nil {
		return nil, errors.Join(fmt.Errorf(loaderBindFailure, err), bindings.Close(ctx))
	}
	linked, err := bindings.Link(ctx, dispatchImports())
	if err != nil {
		return nil, errors.Join(fmt.Errorf(loaderBindFailure, err), stub.Close(ctx), bindings.Close(ctx))
	}
	return &Loader{engine: engine, bindings: bindings, stub: stub, linked: linked}, nil
}

func (loader *Loader) Close(ctx context.Context) (err error) {
	return errors.Join(loader.linked.Close(ctx), loader.stub.Close(ctx), loader.bindings.Close(ctx))
}

func (loader *Loader) Compile(
	ctx context.Context,
	wasm []byte,
) (
	module *LoaderModule,
	err error,
) {
	var component *wacogo.Component
	err = guard(compileAction, func() (loadErr error) {
		component, loadErr = loader.engine.LoadComponent(ctx, bytes.NewReader(wasm))
		return loadErr
	})
	if err != nil {
		return nil, fmt.Errorf(compileFailure, err)
	}
	if err = checkImports(component.Imports()); err != nil {
		return nil, fmt.Errorf(compileFailure, joinClose(ctx, err, component))
	}
	return &LoaderModule{component: component}, nil
}

func (loader *Loader) Instantiate(
	ctx context.Context,
	module *LoaderModule,
	imports Imports,
) (
	instance *Instance,
	err error,
) {
	return newInstance(ctx, loader, module, imports)
}
