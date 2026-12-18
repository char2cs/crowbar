package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"

	partite "github.com/partite-ai/wacogo"
	"github.com/tetratelabs/wazero"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/compilecache"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	loaderFailure = "runtime: new loader: %w"
	cacheFailure  = "runtime: compile cache: %w"
	admitFailure  = "runtime: admit instance: %w"
	storeFailure  = "runtime: store compiled module: %w"
	nativeFailure = "runtime: native code cache: %w"
	nativeDir     = "native"
)

type wacogo struct {
	config Config
	engine *partite.Engine
	loader loader.Loader
	cache  compilecache.Cache
	memory memory.Budget
	native wazero.CompilationCache
}

func open(
	ctx context.Context,
	config Config,
) (
	runtime *wacogo,
	err error,
) {
	native, err := wazero.NewCompilationCacheWithDir(filepath.Join(config.CacheDir, nativeDir))
	if err != nil {
		return nil, fmt.Errorf(nativeFailure, err)
	}
	runtimeConfig := wazero.NewRuntimeConfig().WithCompilationCache(native).WithCloseOnContextDone(true)
	engine := partite.NewEngine(ctx, partite.WithRuntimeConfig(runtimeConfig))
	linker, err := loader.New(ctx, engine, config.Log)
	if err != nil {
		err = errors.Join(err, engine.Close(ctx), native.Close(ctx))
		return nil, fmt.Errorf(loaderFailure, err)
	}
	return &wacogo{
		config: config,
		engine: engine,
		loader: linker,
		cache:  compilecache.New(config.CacheDir),
		memory: memory.NewBudget(config.MemoryBudget),
		native: native,
	}, nil
}

func (runtime *wacogo) Close(ctx context.Context) (err error) {
	return errors.Join(runtime.loader.Close(ctx), runtime.engine.Close(ctx), runtime.native.Close(ctx))
}

func (runtime *wacogo) CacheEntries() (
	count int,
	err error,
) {
	return runtime.cache.Entries()
}

func (runtime *wacogo) Compile(
	ctx context.Context,
	wasm []byte,
) (
	module loader.Module,
	err error,
) {
	digest := sha256.Sum256(wasm)
	key := hex.EncodeToString(digest[:])
	code, hit, err := runtime.cache.Get(key, runtime.config.Version)
	if err != nil {
		return nil, fmt.Errorf(cacheFailure, err)
	}
	if hit {
		return runtime.loader.Compile(ctx, code)
	}
	module, err = runtime.loader.Compile(ctx, wasm)
	if err != nil {
		return nil, err
	}
	if err = runtime.cache.Put(key, runtime.config.Version, wasm); err != nil {
		return nil, fmt.Errorf(storeFailure, errors.Join(err, module.Close(ctx)))
	}
	return module, nil
}

func (runtime *wacogo) Instantiate(
	ctx context.Context,
	module loader.Module,
	imports wit.Imports,
) (
	built guest.Instance,
	err error,
) {
	account, err := runtime.memory.Admit(runtime.config.InstanceMemory)
	if err != nil {
		return nil, fmt.Errorf(admitFailure, err)
	}
	metered := budget.New(runtime.config.Clock)
	inner, err := instance.New(ctx, runtime.loader, module, metered.Wrap(imports), account)
	if err != nil {
		account.Close()
		return nil, err
	}
	return guest.New(inner, metered, runtime.config.Limits, account), nil
}
