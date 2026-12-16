package wacogo

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"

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
	log      io.Writer
	assembly sync.Mutex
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
	return &Loader{engine: engine, bindings: bindings, log: log}, nil
}

func (loader *Loader) Close(ctx context.Context) (err error) {
	return loader.bindings.Close(ctx)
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
	memory *MemoryAccount,
) (
	instance *Instance,
	err error,
) {
	loader.assembly.Lock()
	defer loader.assembly.Unlock()
	return newInstance(ctx, loader, module, imports, memory)
}
