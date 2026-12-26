package runtime

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	partite "github.com/partite-ai/wacogo"
	"github.com/tetratelabs/wazero"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/compilecache"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

type Engine struct {
	config  Config
	engine  *partite.Engine
	linker  loader.Linker
	compile func(ctx context.Context, wasm []byte) (loader.Module, error)
	cache   compilecache.Cache
	memory  memory.Budget
	native  wazero.CompilationCache
}

func (runtime *Engine) Close(ctx context.Context) (err error) {
	return errors.Join(runtime.linker.Close(ctx), runtime.engine.Close(ctx), runtime.native.Close(ctx))
}

const (
	loaderFailure = "runtime: new loader: %w"
	nativeFailure = "runtime: native code cache: %w"
	nativeDir     = "native"
)

func open(
	ctx context.Context,
	config Config,
) (
	runtime *Engine,
	err error,
) {
	native, err := wazero.NewCompilationCacheWithDir(filepath.Join(config.CacheDir, nativeDir))
	if err != nil {
		return nil, fmt.Errorf(nativeFailure, err)
	}
	runtimeConfig := wazero.NewRuntimeConfig().WithCompilationCache(native).WithCloseOnContextDone(true)
	engine := partite.NewEngine(ctx, partite.WithRuntimeConfig(runtimeConfig))
	linker, compile, err := loader.New(ctx, engine, config.Log)
	if err != nil {
		err = errors.Join(err, engine.Close(ctx), native.Close(ctx))
		return nil, fmt.Errorf(loaderFailure, err)
	}
	return &Engine{
		config:  config,
		engine:  engine,
		linker:  linker,
		compile: compile,
		cache:   compilecache.New(config.CacheDir),
		memory:  memory.NewBudget(config.MemoryBudget),
		native:  native,
	}, nil
}
